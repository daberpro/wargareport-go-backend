package models

type Officer struct {
	ID          string `db:"id"`
	Fullname    string `db:"fullname"`
	BadgeNumber string `db:"badge_number"`
	Division    string `db:"division"`
	Account     Account
	Agency      Agency
}
