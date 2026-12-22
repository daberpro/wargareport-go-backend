package dtos

import "time"

type AgencyRequestBody struct {
	Name            string  `json:"name" form:"name"`
	Jurisdiction    string  `json:"jurisdiction" form:"jurisdiction"`
	Hotline         string  `json:"hotline" form:"hotline"`
	Email           string  `json:"email" form:"email"`
	Address         string  `json:"address" form:"address"`
	AvgResponseTime float64 `json:"avg_response_time" form:"avg_response_time"`
}

type AgencyResponseBody struct {
	ID              string     `json:"id"`
	Name            string     `json:"name"`
	Jurisdiction    string     `json:"jurisdiction"`
	Hotline         string     `json:"hotline"`
	Email           string     `json:"email"`
	Address         string     `json:"address"`
	AvgResponseTime float64    `json:"avg_response_time"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       *time.Time `json:"updated_at"`
}
