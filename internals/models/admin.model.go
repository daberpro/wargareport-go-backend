package models

type Admin struct {
	ID       string `db:"id"`
	Fullname string `db:"fullname"`
	Account  Account
}
