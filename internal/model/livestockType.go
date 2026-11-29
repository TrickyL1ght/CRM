package model

type LivestockType struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

func (l LivestockType) TableName() string {
	return "livestock_type"
}
