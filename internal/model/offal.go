package model

type Offal struct {
	Id       int    `json:"id"`
	Name     string `json:"name"`
	Multiple bool   `json:"multiple"`
}

func (o Offal) TableName() string {
	return "offal"
}

type Supply_Offal struct {
	OffalId  int    `json:"offal_id"`
	Name     string `json:"name"`
	Quantity int    `json:"quantity"`
}
