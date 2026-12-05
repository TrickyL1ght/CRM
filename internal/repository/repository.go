package repository

import "gorm.io/gorm"

type Repository struct {
	SupplyRepository
	OffalRepository
	SalesRepository
	LivestockTypeRepository
	UserRepository
}

func NewRepository(db *gorm.DB) Repository {
	return Repository{
		NewSupplyRepo(db),
		NewOffalRepo(db),
		NewSalesRepo(db),
		NewLivestockTypeRepo(db),
		NewUserRepo(db),
	}
}
