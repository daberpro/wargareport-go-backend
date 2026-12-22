package dtos

import "time"

type EvidenceRequestBody struct {
	Filename string `form:"filename" json:"filename"`
	FileType string `form:"file_type" json:"file_type"`
	Size     int32  `form:"size" json:"size"`
	File     string `form:"file" json:"file"`
}

type EvidenceResponseBody struct {
	ID        string     `json:"id"`
	Filename  string     `json:"filename"`
	FileType  string     `json:"file_type"`
	Size      int32      `json:"size"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}
