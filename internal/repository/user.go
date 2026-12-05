package repository

import (
	"CRM/internal/model"
	"time"

	"gorm.io/gorm"
)

type UserRepository interface {
	GetUserByLogin(login string) (model.User, error)
	SaveSession(userId int, hash string, expiresAt time.Time) error
	HasSession(hash string) (bool, error)
	DeleteSession(hash string) error
	CreateUser(user model.User) error
	GetUserByToken(hash string) (model.User, error)
	GetUserList() ([]model.User, error)
	DeleteUser(id int) error
}

type UserRepo struct{ db *gorm.DB }

func (r *UserRepo) DeleteUser(id int) error {
	err := r.db.Delete(&model.User{}, id).Error
	return err
}

func (r *UserRepo) GetUserList() ([]model.User, error) {
	var userList []model.User
	if err := r.db.Find(&userList).Error; err != nil {
		return nil, err
	}
	return userList, nil
}

func NewUserRepo(db *gorm.DB) *UserRepo { return &UserRepo{db: db} }

func (r *UserRepo) GetUserByLogin(login string) (model.User, error) {
	var user model.User
	err := r.db.Where("login = ?", login).First(&user).Error
	return user, err
}

func (r *UserRepo) SaveSession(userId int, hash string, expiresAt time.Time) error {
	return r.db.Model(&model.User{}).Where("id = ?", userId).Updates(map[string]interface{}{
		"session_hash": hash, "session_expires_at": expiresAt,
	}).Error
}

func (r *UserRepo) HasSession(hash string) (bool, error) {
	var count int64
	err := r.db.Model(&model.User{}).Where("session_hash = ? AND session_expires_at > NOW()", hash).Count(&count).Error
	return count == 1, err
}

func (r *UserRepo) DeleteSession(hash string) error {
	return r.db.Model(&model.User{}).Where("session_hash = ?", hash).Updates(map[string]interface{}{
		"session_hash": nil, "session_expires_at": nil,
	}).Error
}

func (r *UserRepo) CreateUser(user model.User) error {
	if err := r.db.Create(&user).Error; err != nil {
		return err
	}
	return nil
}

func (r *UserRepo) GetUserByToken(hash string) (model.User, error) {
	var user model.User
	if err := r.db.Where("session_hash = ?", hash).First(&user).Error; err != nil {
		return user, err
	}
	return user, nil
}
