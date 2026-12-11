package service

import (
	"CRM/internal/model"
	"CRM/internal/repository"
)

type LivestockTypeService interface {
	GetLivestockTypeList() ([]model.LivestockType, error)
	GetLivestockTypeById(id int) (model.LivestockType, error)
	CreateLivestockType(livestockType model.LivestockType) error
	UpdateLivestockType(livestockType model.LivestockType) error
	DeleteLivestockType(id int) error
}

type LivestockTypeServ struct {
	repository repository.Repository
}

func NewLivestockTypeServ(repository repository.Repository) *LivestockTypeServ {
	return &LivestockTypeServ{repository}
}

func (s *LivestockTypeServ) GetLivestockTypeList() ([]model.LivestockType, error) {
	return s.repository.GetLivestockTypeList()
}

func (s *LivestockTypeServ) GetLivestockTypeById(id int) (model.LivestockType, error) {
	return s.repository.GetLivestockTypeById(id)
}

func (s *LivestockTypeServ) CreateLivestockType(livestockType model.LivestockType) error {
	return s.repository.CreateLivestockType(livestockType)
}

func (s *LivestockTypeServ) UpdateLivestockType(livestockType model.LivestockType) error {
	return s.repository.UpdateLivestockType(livestockType)
}

func (s *LivestockTypeServ) DeleteLivestockType(id int) error {
	return s.repository.DeleteLivestockType(id)
}
