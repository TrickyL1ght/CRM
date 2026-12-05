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
	Login(login, password string) (string, bool, error)
	HasSession(token string) (bool, error)
	Logout(token string) error
	GetUserByToken(token string) (model.User, error)
	CreateUser(login, password string, hasAdminRule bool) error
	GetUserList() ([]model.User, error)
	DeleteUser(id int) error
	UserIsAdmin(token string) (bool, error)
}

type UserServ struct{ repository repository.UserRepository }

func (s *UserServ) DeleteUser(id int) error {
	return s.repository.DeleteUser(id)
}

func (s *UserServ) GetUserList() ([]model.User, error) {
	return s.repository.GetUserList()
}

func NewUserServ(repo repository.UserRepository) *UserServ { return &UserServ{repository: repo} }

func (s *UserServ) Login(login, password string) (string, bool, error) {
	user, err := s.repository.GetUserByLogin(strings.TrimSpace(login))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", false, ErrInvalidCredentials
	}
	if err != nil {
		return "", false, err
	}
	if len(password) > 72 || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		return "", false, ErrInvalidCredentials
	}
	token := rand.Text()
	err = s.repository.SaveSession(user.Id, sessionHash(token), time.Now().Add(8*time.Hour))
	if err != nil {
		return "", false, err
	}
	return token, user.HasAdminRule, nil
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

func (s *UserServ) CreateUser(login, password string, hasAdminRule bool) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return s.repository.CreateUser(model.User{Login: login, PasswordHash: string(hash), HasAdminRule: hasAdminRule})
}

func (s *UserServ) GetUserByToken(token string) (model.User, error) {
	hash := sessionHash(token)
	return s.repository.GetUserByToken(hash)
}

func (s *UserServ) UserIsAdmin(token string) (bool, error) {
	client, err := s.GetUserByToken(token)
	if err != nil {
		return false, err
	}

	if !client.HasAdminRule {
		return false, nil
	}
	return true, nil
}
