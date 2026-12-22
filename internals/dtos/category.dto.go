package dtos

import "time"

type CategoryRequestBody struct {
	Name     string  `json:"name"`
	AgencyId string  `json:"agency_id"`
	SLA      int32   `json:"sla"`
	Label    string  `json:"label"`
	Hint     *string `json:"hint"`
}

type CategoryResponseBody struct {
	ID        string             `json:"id"`
	Name      string             `json:"name"`
	Agency    AgencyResponseBody `json:"agency"`
	SLA       int32              `json:"sla"`
	Label     string             `json:"label"`
	Hint      *string            `json:"hint"`
	CreatedAt time.Time          `json:"created_at"`
	UpdatedAt *time.Time         `json:"updated_at"`
}
