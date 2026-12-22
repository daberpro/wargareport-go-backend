package models

type Officer struct {
	ID          string `db:"id"`
	Fullname    string `db:"fullname"`
	AgencyID    string `db:"agency_id"`
	BadgeNumber string `db:"badge_number"`
	Division    string `db:"division"`
	Account     Account
}
