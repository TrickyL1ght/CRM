package model

type Supply struct {
	Id              int            `json:"id"`
	LivestockTypeId int            `json:"livestockType,omitempty" gorm:"column:livestock_type"`
	DateOfReceipt   int64          `json:"dateOfReceipt,omitempty"`
	CommingFrom     string         `json:"commingFrom,omitempty"`
	Weight          int            `json:"weight,omitempty"`
	Offals          []Supply_Offal `json:"offals" gorm:"many2many:supply_offal"`
	Sale            []Sale         `json:"sale"`
}

func (s Supply) TableName() string {
	return "supply"
}

type SupplyListResponse struct {
	Id            int            `json:"id"`
	LivestockType LivestockType  `json:"livestockType,omitempty"`
	DateOfReceipt int64          `json:"dateOfReceipt,omitempty"`
	CommingFrom   string         `json:"commingFrom,omitempty"`
	Weight        int            `json:"weight,omitempty"`
	Offals        []Supply_Offal `json:"offals" gorm:"many2many:supply_offal"`
	Sale          []Sale         `json:"sale"`
	Remainder     int            `json:"remainder"`
}

type SupplyOffal struct {
}
