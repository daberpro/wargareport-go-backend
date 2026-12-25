package enums

type UserRole string

const (
	UserRoleAdmin   UserRole = "admin"
	UserRoleCitizen UserRole = "citizen"
	UserRoleOfficer UserRole = "officer"
)

type OfficerDivision string

const (
	OfficerDivisionLead   OfficerDivision = "lead"
	OfficerDivisionMember OfficerDivision = "member"
)

type ReportStatus string

const (
	ReportStatusSubmitted ReportStatus = "submitted"
	ReportStatusReceived  ReportStatus = "received"
	ReportStatusInReview  ReportStatus = "in_review"
	ReportStatusAssigned  ReportStatus = "assigned"
	ReportStatusAwaiting  ReportStatus = "awaiting"
	ReportStatusResolved  ReportStatus = "resolved"
	ReportStatusClosed    ReportStatus = "closed"
)

type Priority string

const (
	PriorityHigh   Priority = "high"
	PriorityMedium Priority = "medium"
	PriorityLow    Priority = "low"
)

type NotificationCategory string

const (
	NotificationCategoryStatus  NotificationCategory = "status"
	NotificationCategoryReplied NotificationCategory = "replied"
)
