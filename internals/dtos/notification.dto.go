package dtos

import "time"

type NotificationRequestBody struct {
	Title    string  `json:"title" form:"title"`
	Category *string `json:"category" form:"category"`
	Content  string  `json:"content" form:"content"`
}

type NotificationResposeBody struct {
	ID        string     `json:"id"`
	Title     string     `json:"title"`
	Category  *string    `json:"category"`
	CreatedAt time.Time  `json:"created_at"`
	ReadAt    *time.Time `json:"read_at"`
	Content   string     `json:"content"`
}
