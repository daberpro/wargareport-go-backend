package dtos

import "time"

type AccountRequestBody struct {
	Email    string  `json:"email" form:"email"`
	Role     string  `json:"role" form:"role"`
	Password string  `json:"password" form:"password"`
	Avatar   *string `json:"avatar" form:"avatar"`
}

type AccountResponseBody struct {
	ID        string     `json:"id"`
	Email     string     `json:"email"`
	Role      string     `json:"role"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}
