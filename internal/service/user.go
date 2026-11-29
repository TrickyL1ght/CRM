package service

import (
	"CRM/internal/model"
	"CRM/internal/repository"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var (
	ErrInvalidRegistration = errors.New("логин должен содержать от 1 до 64 символов, пароль — от 8 символов до 72 байт")
	ErrLoginTaken          = errors.New("этот логин уже занят")
	ErrInvalidCredentials  = errors.New("неверный логин или пароль")
)

type UserService interface {
	Register(login, password string) error
	Login(login, password string) (string, error)
	HasSession(token string) (bool, error)
	Logout(token string) error
}

type UserServ struct{ repository repository.UserRepository }

func NewUserServ(repo repository.UserRepository) *UserServ { return &UserServ{repository: repo} }

func (s *UserServ) Register(login, password string) error {
	login = strings.TrimSpace(login)
	if login == "" || utf8.RuneCountInString(login) > 64 || utf8.RuneCountInString(password) < 8 || len(password) > 72 {
		return ErrInvalidRegistration
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	created, err := s.repository.CreateUser(model.User{Login: login, PasswordHash: string(hash)})
	if err != nil {
		return err
	}
	if !created {
		return ErrLoginTaken
	}
	return nil
}

func (s *UserServ) Login(login, password string) (string, error) {
	user, err := s.repository.GetUserByLogin(strings.TrimSpace(login))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", ErrInvalidCredentials
	}
	if err != nil {
		return "", err
	}
	if len(password) > 72 || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		return "", ErrInvalidCredentials
	}
	token := rand.Text()
	err = s.repository.SaveSession(user.Id, sessionHash(token), time.Now().Add(8*time.Hour))
	if err != nil {
		return "", err
	}
	return token, nil
}

func sessionHash(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

func (s *UserServ) HasSession(token string) (bool, error) {
	return s.repository.HasSession(sessionHash(token))
}

func (s *UserServ) Logout(token string) error {
	return s.repository.DeleteSession(sessionHash(token))
}
