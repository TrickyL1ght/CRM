package model

type User struct {
	Id           int
	Login        string
	PasswordHash string `json:"-"`
}
