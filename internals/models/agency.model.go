package models

import (
	"time"
)

type Agency struct {
	ID              string     `db:"id"`
	Name            string     `db:"name"`
	Jurisdiction    string     `db:"jurisdiction"`
	Hotline         string     `db:"hotline"`
	Email           string     `db:"email"`
	Address         string     `db:"address"`
	AvgResponseTime float64    `db:"avg_response_time"`
	CreatedAt       time.Time  `db:"created_at"`
	UpdatedAt       *time.Time `db:"updated_at"`
}
