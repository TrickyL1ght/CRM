package service

import (
	"CRM/internal/model"
	"CRM/internal/repository"
)

type SupplyService interface {
	CreateSupply(supply model.Supply) error
	ListSupplies() ([]model.Supply, error)
	GetSupply(id int) (model.Supply, error)
	UpdateSupply(supply model.Supply) error
	DeleteSupply(id int) error
}

type SupplyServ struct {
	repository repository.Repository
}

func NewSupplyServ(repository repository.Repository) *SupplyServ {
	return &SupplyServ{repository}
}

func (s SupplyServ) CreateSupply(supply model.Supply) error {
	return s.repository.CreateSupply(supply)
}

func (s SupplyServ) ListSupplies() ([]model.Supply, error) {
	supply_list, err := s.repository.ListSupplies()
	if err != nil {
		return nil, err
	}

	var supplyIds []int

	for _, supply := range supply_list {
		supplyIds = append(supplyIds, supply.Id)
	}

	offalsBySupply, err := s.repository.GetSupplyOffal(supplyIds)
	if err != nil {
		return nil, err
	}

	for i := range supply_list {
		supply_list[i].Offals = offalsBySupply[supply_list[i].Id]
	}

	return supply_list, err
}

func (s SupplyServ) GetSupply(id int) (model.Supply, error) {
	supply, err := s.repository.GetSupply(id)
	if err != nil {
		return model.Supply{}, err
	}
	offalBySupply, err := s.repository.GetSupplyOffal([]int{supply.Id})
	supply.Offals = offalBySupply[supply.Id]
	return supply, err
}

func (s SupplyServ) UpdateSupply(supply model.Supply) error {
	return s.repository.UpdateSupply(supply)
}

func (s SupplyServ) DeleteSupply(id int) error {
	return s.repository.DeleteSupply(id)
}
