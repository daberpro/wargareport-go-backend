package models

import (
	"time"
)

type Notification struct {
	ID        string     `db:"id"`
	ReportID  string     `db:"report_id"`
	UserID    string     `db:"user_id"`
	Title     string     `db:"title"`
	Category  *string    `db:"category"`
	CreatedAt time.Time  `db:"created_at"`
	ReadAt    *time.Time `db:"read_at"`
	Content   string     `db:"content"`
}
