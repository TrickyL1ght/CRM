package main

import (
	"archive/zip"
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode"
	"unsafe"

	"CRM/internal/handlers"
	"CRM/internal/repository"
	"CRM/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/sys/windows"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	input := bufio.NewReader(os.Stdin)
	if err := run(ctx, input); err != nil && ctx.Err() == nil {
		fmt.Fprintln(os.Stderr, "CRM не запустилась:", err)
		var mode uint32
		if windows.GetConsoleMode(windows.Handle(os.Stdin.Fd()), &mode) == nil {
			fmt.Println("Нажмите Enter, чтобы закрыть окно.")
			_, _ = input.ReadString('\n')
		}
		os.Exit(1)
	}
}

func run(ctx context.Context, input *bufio.Reader) error {
	home := os.Getenv("CRM_PORTABLE_DATA")
	if home == "" {
		home = filepath.Join(os.Getenv("LOCALAPPDATA"), "MyasopromCRM")
	}
	if !filepath.IsAbs(home) {
		return errors.New("не удалось определить абсолютный путь к папке данных CRM")
	}
	if err := os.MkdirAll(home, 0700); err != nil {
		return err
	}
	home, err := postgresPath(home)
	if err != nil {
		return err
	}
	lockPath, err := windows.UTF16PtrFromString(filepath.Join(home, "crm.lock"))
	if err != nil {
		return err
	}
	lock, err := windows.CreateFile(lockPath, windows.GENERIC_WRITE, 0, nil, windows.OPEN_ALWAYS, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if errors.Is(err, windows.ERROR_SHARING_VIOLATION) {
		return errors.New("CRM уже запущена для этого пользователя")
	}
	if err != nil {
		return err
	}
	defer windows.CloseHandle(lock)

	fmt.Println("Подготовка компонентов CRM…")
	runtimeDir, err := os.MkdirTemp(home, "runtime-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(runtimeDir)
	if err := unpack(runtimeDir); err != nil {
		return fmt.Errorf("распаковка компонентов: %w", err)
	}
	job, err := processJob()
	if err != nil {
		return err
	}
	defer windows.CloseHandle(job)

	pgBin := filepath.Join(runtimeDir, "pgsql", "bin")
	dataDir := filepath.Join(home, "postgresql")
	databasePassword, err := prepareCluster(ctx, home, pgBin, dataDir)
	if err != nil {
		return err
	}
	pgAddress, err := freeAddress()
	if err != nil {
		return err
	}
	_, pgPort, _ := net.SplitHostPort(pgAddress)
	pgLog := filepath.Join(home, "postgresql.log")
	pgDone, err := startPostgres(ctx, pgBin, dataDir, pgPort, pgLog, job)
	if err != nil {
		return fmt.Errorf("запуск PostgreSQL (%s): %w", pgLog, err)
	}
	defer stopPostgres(pgBin, dataDir)

	databaseURL := url.URL{Scheme: "postgres", User: url.UserPassword("crm", databasePassword), Host: pgAddress, Path: "/postgres", RawQuery: "sslmode=disable"}
	if err := setupDatabase(ctx, databaseURL.String(), filepath.Join(runtimeDir, "migrations"), input, pgDone); err != nil {
		return fmt.Errorf("подготовка базы (%s): %w", pgLog, err)
	}
	return serve(ctx, runtimeDir, databaseURL.String(), job, pgDone)
}

func postgresPath(path string) (string, error) {
	nonASCII := func(r rune) bool { return r > unicode.MaxASCII }
	if strings.IndexFunc(path, nonASCII) < 0 {
		return path, nil
	}
	// PostgreSQL bootstrap SQL expects UTF-8 but paths can come from the Windows code page.
	long, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return "", err
	}
	short := make([]uint16, 32768)
	if size, err := windows.GetShortPathName(long, &short[0], uint32(len(short))); err == nil && size < uint32(len(short)) {
		alias := windows.UTF16ToString(short[:size])
		if alias != "" && strings.IndexFunc(alias, nonASCII) < 0 {
			return alias, nil
		}
	}
	return "", errors.New("задайте CRM_PORTABLE_DATA с абсолютным путём к папке без кириллицы и других символов вне ASCII")
}

func unpack(destination string) error {
	path, err := os.Executable()
	if err != nil {
		return err
	}
	archive, err := zip.OpenReader(path)
	if err != nil {
		return err
	}
	defer archive.Close()
	for _, entry := range archive.File {
		if entry.FileInfo().IsDir() {
			continue
		}
		name, err := filepath.Localize(strings.ReplaceAll(entry.Name, `\`, `/`))
		if err != nil {
			return fmt.Errorf("%q: %w", entry.Name, err)
		}
		path := filepath.Join(destination, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return err
		}
		if err := extractFile(entry, path); err != nil {
			return err
		}
	}
	return nil
}

func extractFile(entry *zip.File, path string) error {
	source, err := entry.Open()
	if err != nil {
		return err
	}
	defer source.Close()
	target, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(target, source)
	return errors.Join(copyErr, target.Close())
}

func prepareCluster(ctx context.Context, home, pgBin, dataDir string) (string, error) {
	passwordFile := filepath.Join(home, "postgresql-password")
	password, err := os.ReadFile(passwordFile)
	if errors.Is(err, os.ErrNotExist) {
		if _, existingErr := os.Stat(dataDir); !errors.Is(existingErr, os.ErrNotExist) {
			return "", fmt.Errorf("не удалось прочитать пароль существующей базы: %w", err)
		}
		var secret [32]byte
		if _, err := rand.Read(secret[:]); err != nil {
			return "", err
		}
		password = []byte(hex.EncodeToString(secret[:]))
		err = os.WriteFile(passwordFile, password, 0600)
	}
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(filepath.Join(dataDir, "PG_VERSION")); err == nil {
		return string(password), nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	fmt.Println("Создание локальной базы PostgreSQL…")
	staging, err := os.MkdirTemp(home, "db-init-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(staging)
	init := exec.CommandContext(ctx, filepath.Join(pgBin, "initdb.exe"), "-D", staging,
		"-U", "crm", "--encoding=UTF8", "--locale=C", "--auth=scram-sha-256", "--pwfile="+passwordFile)
	if output, err := init.CombinedOutput(); err != nil {
		return "", fmt.Errorf("initdb: %w\n%s", err, output)
	}
	return string(password), os.Rename(staging, dataDir)
}

func setupDatabase(ctx context.Context, dsn, migrations string, input *bufio.Reader, pgDone <-chan error) error {
	startup, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	var database *pgx.Conn
	for {
		conn, err := pgx.Connect(startup, dsn)
		if err == nil {
			database = conn
			break
		}
		var pgError error
		select {
		case pgError = <-pgDone:
			return fmt.Errorf("PostgreSQL завершился: %v", pgError)
		case <-startup.Done():
			return err
		case <-time.After(150 * time.Millisecond):
		}
	}
	defer database.Close(context.Background())
	if _, err := database.Exec(ctx, `CREATE TABLE IF NOT EXISTS crm_portable_migrations (name text PRIMARY KEY)`); err != nil {
		return err
	}
	files, err := filepath.Glob(filepath.Join(migrations, "*.up.sql"))
	if err != nil || len(files) == 0 {
		return errors.New("не удалось найти миграции CRM")
	}
	for _, file := range files {
		if err := applyMigration(ctx, database, file); err != nil {
			return fmt.Errorf("миграция %s: %w", filepath.Base(file), err)
		}
	}
	var hasAdmin bool
	if err := database.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE has_admin_rule)`).Scan(&hasAdmin); err != nil || hasAdmin {
		return err
	}
	return createAdmin(ctx, database, input)
}

func applyMigration(ctx context.Context, database *pgx.Conn, path string) error {
	name := filepath.Base(path)
	var applied bool
	if err := database.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM crm_portable_migrations WHERE name = $1)`, name).Scan(&applied); err != nil || applied {
		return err
	}
	sql, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	tx, err := database.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	if _, err := tx.Exec(ctx, string(sql), pgx.QueryExecModeSimpleProtocol); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO crm_portable_migrations (name) VALUES ($1)`, name); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func createAdmin(ctx context.Context, database *pgx.Conn, input *bufio.Reader) error {
	fmt.Println("Первый запуск. Логин администратора: admin")
	for {
		fmt.Print("Задайте пароль (от 8 символов, до 72 байт): ")
		password, err := readPassword(input)
		if err != nil {
			return err
		}
		if len([]rune(password)) < 8 || len(password) > 72 {
			fmt.Println("Введите пароль указанной длины.")
			continue
		}
		fmt.Print("Повторите пароль: ")
		confirmation, err := readPassword(input)
		if err != nil {
			return err
		}
		if password != confirmation {
			fmt.Println("Пароли различаются.")
			continue
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		_, err = database.Exec(ctx, `INSERT INTO users (login, password_hash, has_admin_rule) VALUES ('admin', $1, true)`, string(hash))
		return err
	}
}

func readPassword(input *bufio.Reader) (string, error) {
	console := windows.Handle(os.Stdin.Fd())
	var mode uint32
	if windows.GetConsoleMode(console, &mode) == nil {
		if err := windows.SetConsoleMode(console, mode&^windows.ENABLE_ECHO_INPUT); err != nil {
			return "", err
		}
		defer windows.SetConsoleMode(console, mode)
	}
	line, err := input.ReadString('\n')
	fmt.Println()
	return strings.TrimRight(line, "\r\n"), err
}

func serve(ctx context.Context, dir, dsn string, job windows.Handle, pgDone <-chan error) error {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return err
	}
	pool, err := db.DB()
	if err != nil {
		return err
	}
	defer pool.Close()
	api, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	gin.SetMode(gin.ReleaseMode)
	server := &http.Server{Handler: handlers.NewHandler(service.NewService(repository.NewRepository(db))).InitRoutes(), ReadHeaderTimeout: 5 * time.Second}
	go server.Serve(api)
	defer server.Close()

	address := "127.0.0.1:5173"
	probe, err := net.Listen("tcp4", address)
	if err != nil {
		address, err = freeAddress()
		if err != nil {
			return err
		}
	} else {
		probe.Close()
	}
	_, port, _ := net.SplitHostPort(address)
	node := exec.Command(filepath.Join(dir, "node.exe"), filepath.Join(dir, "frontend", "server.mjs"))
	node.Env = append(os.Environ(), "FRONTEND_PORT="+port, "API_TARGET=http://"+api.Addr().String())
	node.Stdout, node.Stderr = os.Stdout, os.Stderr
	nodeDone, err := startChild(job, node)
	if err != nil {
		return fmt.Errorf("запуск интерфейса: %w", err)
	}
	defer stopChild(node, nodeDone)
	page := "http://" + address + "/login"
	if err := waitForPage(ctx, page, nodeDone); err != nil {
		return err
	}
	fmt.Printf("CRM готова: %s\nДля завершения нажмите Ctrl+C.\n", page)
	if os.Getenv("CRM_PORTABLE_NO_BROWSER") != "1" {
		_ = exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", page).Run()
	}
	select {
	case <-ctx.Done():
		return nil
	case err := <-pgDone:
		return fmt.Errorf("PostgreSQL завершился: %v", err)
	case err := <-nodeDone:
		return fmt.Errorf("сервер интерфейса завершился: %v", err)
	}
}

func waitForPage(ctx context.Context, page string, nodeDone <-chan error) error {
	startup, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	client := &http.Client{Timeout: time.Second}
	for {
		request, err := http.NewRequestWithContext(startup, http.MethodGet, page, nil)
		if err != nil {
			return err
		}
		if response, err := client.Do(request); err == nil {
			response.Body.Close()
			if response.StatusCode == http.StatusOK {
				return nil
			}
		}
		select {
		case err := <-nodeDone:
			return fmt.Errorf("сервер интерфейса завершился: %v", err)
		case <-startup.Done():
			return fmt.Errorf("интерфейс недоступен: %w", startup.Err())
		case <-time.After(150 * time.Millisecond):
		}
	}
}

func freeAddress() (string, error) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	defer listener.Close()
	return listener.Addr().String(), nil
}

func processJob() (windows.Handle, error) {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return 0, err
	}
	limits := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{}
	limits.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	if _, err := windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&limits)), uint32(unsafe.Sizeof(limits))); err != nil {
		windows.CloseHandle(job)
		return 0, err
	}
	return job, nil
}

func startChild(job windows.Handle, command *exec.Cmd) (<-chan error, error) {
	command.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NEW_PROCESS_GROUP, HideWindow: true}
	if err := command.Start(); err != nil {
		return nil, err
	}
	process, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(command.Process.Pid))
	if err == nil {
		err = windows.AssignProcessToJobObject(job, process)
		windows.CloseHandle(process)
	}
	if err != nil {
		_ = command.Process.Kill()
		_ = command.Wait()
		return nil, err
	}
	done := make(chan error, 1)
	go func() {
		done <- command.Wait()
		close(done)
	}()
	return done, nil
}

func startPostgres(ctx context.Context, bin, data, port, log string, job windows.Handle) (<-chan error, error) {
	if err := os.WriteFile(log, nil, 0600); err != nil {
		return nil, err
	}
	// pg_ctl starts the Windows server with a restricted token when launched from an elevated shell.
	start := exec.CommandContext(ctx, filepath.Join(bin, "pg_ctl.exe"), "start", "-D", data,
		"-l", log, "-o", "-h 127.0.0.1 -p "+port, "-w", "-t", "20")
	controlLog := filepath.Join(filepath.Dir(log), "pg_ctl.log")
	output, err := os.Create(controlLog)
	if err != nil {
		return nil, err
	}
	// The background server may inherit the handles pg_ctl receives.
	start.Stdout, start.Stderr = output, output
	err = start.Run()
	output.Close()
	if err != nil {
		stopPostgres(bin, data)
		return nil, fmt.Errorf("pg_ctl (%s): %w", controlLog, err)
	}
	done, err := watchPostgres(data, job)
	if err != nil {
		stopPostgres(bin, data)
	}
	return done, err
}

func watchPostgres(data string, job windows.Handle) (<-chan error, error) {
	contents, err := os.ReadFile(filepath.Join(data, "postmaster.pid"))
	if err != nil {
		return nil, err
	}
	line, _, _ := strings.Cut(string(contents), "\n")
	pid, err := strconv.Atoi(strings.TrimSpace(line))
	if err != nil || pid <= 0 {
		return nil, errors.New("некорректный PID PostgreSQL")
	}
	process, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE|windows.SYNCHRONIZE, false, uint32(pid))
	if err != nil {
		return nil, err
	}
	if err := windows.AssignProcessToJobObject(job, process); err != nil {
		windows.CloseHandle(process)
		return nil, err
	}
	done := make(chan error, 1)
	go func() {
		defer close(done)
		defer windows.CloseHandle(process)
		_, err := windows.WaitForSingleObject(process, windows.INFINITE)
		if err == nil {
			err = errors.New("сервер PostgreSQL остановлен")
		}
		done <- err
	}()
	return done, nil
}

func stopPostgres(bin, data string) {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	_ = exec.CommandContext(ctx, filepath.Join(bin, "pg_ctl.exe"), "stop", "-D", data, "-m", "fast", "-w", "-t", "10").Run()
}

func stopChild(command *exec.Cmd, done <-chan error) {
	_ = command.Process.Kill()
	<-done
}
