package models

import (
	"time"
)

type Category struct {
	ID        string     `db:"id"`
	Name      string     `db:"name"`
	SLA       int32      `db:"sla"`
	Label     string     `db:"label"`
	Hint      string     `db:"hint"`
	CreatedAt time.Time  `db:"created_at"`
	UpdatedAt *time.Time `db:"updated_at"`
	Agency    Agency
}
