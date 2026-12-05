package handlers

import (
	"CRM/internal/model"
	"CRM/internal/repository"
	"CRM/internal/service"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type testUsers struct {
	user      model.User
	hash      string
	expiresAt time.Time
}

func (r *testUsers) GetUserByLogin(login string) (model.User, error) {
	if login != r.user.Login {
		return model.User{}, gorm.ErrRecordNotFound
	}
	return r.user, nil
}

func (r *testUsers) SaveSession(id int, hash string, expiresAt time.Time) error {
	r.hash, r.expiresAt = hash, expiresAt
	return nil
}

func (r *testUsers) HasSession(hash string) (bool, error) {
	return r.hash == hash && time.Now().Before(r.expiresAt), nil
}

func (r *testUsers) DeleteSession(hash string) error {
	if r.hash == hash {
		r.hash = ""
	}
	return nil
}

type testOffals struct{}

func (testOffals) GetOffalList() ([]model.Offal, error) { return []model.Offal{}, nil }

func TestUserSession(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("long password"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	users := &testUsers{user: model.User{Id: 1, Login: "employee", PasswordHash: string(hash)}}
	services := service.NewService(repository.Repository{UserRepository: users, OffalRepository: testOffals{}})
	router := NewHandler(services).InitRoutes()
	call := func(method, path, body, token string, want int) string {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("%s %s: got %d, want %d", method, path, w.Code, want)
		}
		return w.Body.String()
	}
	const credentials = `{"login":"employee","password":"long password"}`
	login := func() string {
		t.Helper()
		body := call("POST", "/auth/login", credentials, "", 200)
		var response struct{ Token string }
		if err := json.Unmarshal([]byte(body), &response); err != nil || response.Token == "" {
			t.Fatal("login response is missing a token")
		}
		return response.Token
	}
	for _, route := range router.Routes() {
		if route.Path == "/auth/login" {
			continue
		}
		call(route.Method, strings.ReplaceAll(route.Path, ":id", "1"), "", "", http.StatusUnauthorized)
	}
	call("POST", "/auth/login", `{"login":"unknown","password":"long password"}`, "", 401)
	call("POST", "/auth/login", `{"login":"employee","password":"wrong"}`, "", 401)
	first := login()
	call("POST", "/auth/register", credentials, first, 404)
	call("GET", "/offal", "", first, 200)
	second := login()
	call("GET", "/offal", "", first, 401)
	call("POST", "/auth/logout", "", second, 204)
	call("GET", "/offal", "", second, 401)
	third := login()
	users.expiresAt = time.Now().Add(-time.Minute)
	call("GET", "/offal", "", third, 401)
}
