package repository

import (
	"CRM/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"time"
)

type UserRepository interface {
	CreateUser(user model.User) (bool, error)
	GetUserByLogin(login string) (model.User, error)
	SaveSession(userId int, hash string, expiresAt time.Time) error
	HasSession(hash string) (bool, error)
	DeleteSession(hash string) error
}

type UserRepo struct{ db *gorm.DB }

func NewUserRepo(db *gorm.DB) *UserRepo { return &UserRepo{db: db} }

func (r *UserRepo) CreateUser(user model.User) (bool, error) {
	result := r.db.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "login"}}, DoNothing: true}).Create(&user)
	return result.RowsAffected == 1, result.Error
}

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
