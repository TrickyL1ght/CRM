package model

type Order struct {
	OrderId int `gorm:"autoIncrement"`
	SaleId  int `gorm:"many2many:orders"`
}
type Sale struct {
	Id            int   `json:"sales_id"`
	Weight        int   `json:"weight"`
	Date          int64 `json:"date"`
	LivestockType int   `json:"livestockType"`
	OffalId       int   `json:"offalId" gorm:"default:null"`
	SupplyId      int   `json:"supplyId"`
}

func (s Sale) TableName() string {
	return "sales"
}

type CreateOrderRequest struct {
	Sales []Sale `json:"sales"`
}
