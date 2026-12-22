package models

import (
	"time"
)

type Evidence struct {
	ID        string     `db:"id"`
	Filename  string     `db:"filename"`
	FileType  string     `db:"file_type"`
	Size      int32      `db:"size"`
	CreatedAt time.Time  `db:"created_at"`
	UpdatedAt *time.Time `db:"updated_at"`
	ReportID  Report
}
