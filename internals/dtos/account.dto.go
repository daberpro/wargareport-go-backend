package dtos

import (
	"time"

	"github.com/daberpro/wargareport-go-backend/internals/lib/enums"
)

type AccountRequestBody struct {
	ID       string         `json:"id"`
	Email    string         `json:"email" form:"email"`
	Role     enums.UserRole `json:"role" form:"role"`
	Password string         `json:"password" form:"password"`
	Avatar   *string        `json:"avatar" form:"avatar"`
}

type AccountResponseBody struct {
	ID        string         `json:"id"`
	Email     string         `json:"email"`
	Role      enums.UserRole `json:"role"`
	Avatar    *string        `json:"avatar"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt *time.Time     `json:"updated_at"`
	Password  string         `json:"password,omitempty"`
}
