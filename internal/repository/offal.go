package repository

import (
	"CRM/internal/model"

	"gorm.io/gorm"
)

type OffalRepository interface {
	GetOffalList() ([]model.Offal, error)
	UpdateOffal(offal model.Offal) error
	GetSupplyOffal(supplyIds []int) (map[int][]model.Supply_Offal, error)
}
type OffalRepo struct {
	db *gorm.DB
}

func NewOffalRepo(db *gorm.DB) *OffalRepo {
	return &OffalRepo{db: db}
}

func (r *OffalRepo) GetOffalList() ([]model.Offal, error) {
	var offalList []model.Offal
	if err := r.db.Find(&offalList).Error; err != nil {
		return nil, err
	}
	return offalList, nil
}

func (r *OffalRepo) UpdateOffal(offal model.Offal) error {
	if err := r.db.Save(&offal).Error; err != nil {
		return err
	}
	return nil
}

func (r *OffalRepo) GetSupplyOffal(supplyIds []int) (map[int][]model.Supply_Offal, error) {
	var supply_offal []struct {
		SupplyId           int
		model.Supply_Offal `gorm:"embedded"`
	}

	if err := r.db.Table("supply_offal AS so").
		Select("so.supply_id, so.offal_id, o.name, so.quantity").
		Joins("JOIN offal AS o ON so.offal_id = o.id").
		Where("so.supply_id IN ?", supplyIds).
		Scan(&supply_offal).Error; err != nil {
		return nil, err
	}
	rows := make(map[int][]model.Supply_Offal)
	for _, supply := range supply_offal {
		rows[supply.SupplyId] = append(rows[supply.SupplyId], supply.Supply_Offal)
	}
	return rows, nil
}
