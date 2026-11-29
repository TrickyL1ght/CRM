package service

import (
	"CRM/internal/model"
	"CRM/internal/repository"
)

type LivestockTypeService interface {
	GetLivestockTypeList() ([]model.LivestockType, error)
	GetLivestockTypeById(id int) (model.LivestockType, error)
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
