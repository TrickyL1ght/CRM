package model

type Supply struct {
	Id              int           `json:"id"`
	LivestockTypeId int           `json:"livestockType,omitempty" gorm:"column:livestock_type"`
	DateOfReceipt   int64         `json:"dateOfReceipt,omitempty"`
	CommingFrom     string        `json:"commingFrom,omitempty"`
	Weight          int           `json:"weight,omitempty"`
	Offals          []SupplyOffal `json:"offals"`
	Sale            []Sale        `json:"sale"`
}

func (s Supply) TableName() string {
	return "supply"
}

type SupplyListResponse struct {
	Id            int           `json:"id"`
	LivestockType LivestockType `json:"livestockType,omitempty"`
	DateOfReceipt int64         `json:"dateOfReceipt,omitempty"`
	CommingFrom   string        `json:"commingFrom,omitempty"`
	Weight        int           `json:"weight,omitempty"`
	Offals        []SupplyOffal `json:"offals"`
	Sale          []Sale        `json:"sale"`
	Remainder     int           `json:"remainder"`
}

type SupplyOffal struct {
	SupplyId int `json:"-" gorm:"primary_key"`
	OffalId  int `json:"offal_id" gorm:"primary_key"`
	Quantity int `json:"quantity"`
}

func (so SupplyOffal) TableName() string {
	return "supply_offal"
}
