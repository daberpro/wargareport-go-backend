package models

import (
	"time"
)

type ActionHistory struct {
	ID                string    `db:"id"`
	ActionDescription string    `db:"action_description"`
	ReportID          string    `db:"report_id"`
	CreatedAt         time.Time `db:"created_at"`
	AccountID         string    `db:"account_id"`
}
