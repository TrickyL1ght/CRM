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

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var ErrInvalidCredentials = errors.New("неверный логин или пароль")

type UserService interface {
	Login(login, password string) (string, error)
	HasSession(token string) (bool, error)
	Logout(token string) error
	GetUserByToken(token string) (model.User, error)
	CreateUser(user model.User) error
}

type UserServ struct{ repository repository.UserRepository }

func NewUserServ(repo repository.UserRepository) *UserServ { return &UserServ{repository: repo} }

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

func (s *UserServ) CreateUser(user model.User) error {
	return s.repository.CreateUser(user)
}

func (s *UserServ) UserIsAdmin(login string) (bool, error) {
	user, err := s.repository.GetUserByLogin(login)
	if err != nil {
		return false, err
	}
	return user.HasAdminRule, nil
}

func (s *UserServ) GetUserByToken(token string) (model.User, error) {
	hash := sessionHash(token)
	return s.repository.GetUserByToken(hash)
}
