package models

import (
	"time"

	"github.com/daberpro/wargareport-go-backend/internals/lib/enums"
)

type Account struct {
	ID        string         `db:"id"`
	Email     string         `db:"email"`
	Password  string         `db:"password"`
	Role      enums.UserRole `db:"role"`
	Avatar    *string        `db:"avatar"`
	CreatedAt time.Time      `db:"created_at"`
	UpdatedAt *time.Time     `db:"updated_at"`
}
