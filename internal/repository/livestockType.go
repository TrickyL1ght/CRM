package repository

import (
	"CRM/internal/model"

	"gorm.io/gorm"
)

type LivestockTypeRepository interface {
	GetLivestockTypeList() ([]model.LivestockType, error)
	GetLivestockTypeById(id int) (model.LivestockType, error)
	CreateLivestockType(livestockType model.LivestockType) error
	UpdateLivestockType(livestockType model.LivestockType) error
	DeleteLivestockType(id int) error
}

type LivestockTypeRepo struct {
	db *gorm.DB
}

func NewLivestockTypeRepo(db *gorm.DB) *LivestockTypeRepo {
	return &LivestockTypeRepo{db}
}

func (r *LivestockTypeRepo) GetLivestockTypeList() ([]model.LivestockType, error) {
	var livestockTypeList []model.LivestockType
	if err := r.db.Find(&livestockTypeList).Error; err != nil {
		return nil, err
	}
	return livestockTypeList, nil
}

func (r *LivestockTypeRepo) GetLivestockTypeById(id int) (model.LivestockType, error) {
	var livestockType model.LivestockType
	if err := r.db.Where("id = ?", id).First(&livestockType).Error; err != nil {
		return model.LivestockType{}, err
	}
	return livestockType, nil
}

func (r *LivestockTypeRepo) CreateLivestockType(livestockType model.LivestockType) error {
	err := r.db.Create(&livestockType).Error
	return err
}

func (r *LivestockTypeRepo) UpdateLivestockType(livestockType model.LivestockType) error {
	err := r.db.Save(&livestockType).Error
	return err
}

func (r *LivestockTypeRepo) DeleteLivestockType(id int) error {
	err := r.db.Where("id = ?", id).Delete(&model.LivestockType{}).Error
	return err
}
