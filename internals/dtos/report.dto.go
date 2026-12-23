package dtos

import (
	"time"
)

type ReportRequestBody struct {
	Title        string                `json:"title"`
	Details      string                `json:"details"`
	IsAnon       bool                  `json:"is_anon"`
	District     *string               `json:"district"`
	Street       string                `json:"street"`
	Coordinate   Coordinate            `json:"coordinate"`
	EmailAlert   bool                  `json:"email_alert"`
	SMSAlert     bool                  `json:"sms_alert"`
	ReportStatus string                `json:"report_status"`
	Category     string                `json:"category_id"`
	UserId       string                `json:"user_id"`
	Priority     string                `json:"priority"`
	Evidences    []EvidenceRequestBody `json:"evidences"`
	Upvotes      uint64                `json:"upvotes"`
	OfficerId    string                `json:"officer_id"`
}

type ReportStatusRequestBody struct {
	ReportStatus string `json:"report_status"`
	OfficerId    string `json:"officer_id"`
}

type ReportResponseBody struct {
	ID           string                 `json:"id"`
	Title        string                 `json:"title"`
	Details      string                 `json:"details"`
	IsAnon       bool                   `json:"is_anon"`
	District     string                 `json:"district"`
	Street       string                 `json:"street"`
	Coordinate   Coordinate             `json:"coordinate"`
	EmailAlert   bool                   `json:"email_alert"`
	SMSAlert     bool                   `json:"sms_alert"`
	ReportStatus string                 `json:"report_status"`
	CreatedAt    time.Time              `json:"created_at"`
	UpdatedAt    *time.Time             `json:"updated_at"`
	Category     CategoryResponseBody   `json:"category"`
	User         UserResponseBody       `json:"user"`
	Officer      *OfficerResponseBody   `json:"officer"`
	Priority     string                 `json:"priority"`
	Evidences    []EvidenceResponseBody `json:"evidences"`
	Upvotes      uint64                 `json:"upvotes"`
}
