package models

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type Report struct {
	ID           string       `db:"id"`
	Title        string       `db:"title"`
	Details      string       `db:"details"`
	IsAnon       bool         `db:"is_anon"`
	District     string       `db:"district"`
	Street       string       `db:"street"`
	Coordinate   pgtype.Point `db:"coordinate"`
	EmailAlert   bool         `db:"email_alert"`
	SMSAlert     bool         `db:"sms_alert"`
	ReportStatus string       `db:"report_status"`
	CreatedAt    time.Time    `db:"created_at"`
	UpdatedAt    *time.Time   `db:"updated_at"`
	Priority     string       `db:"priority"`
	Citizen      Citizen
	Officer      *Officer
	Category     Category
}
