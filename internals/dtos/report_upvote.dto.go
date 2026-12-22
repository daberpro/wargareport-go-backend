package dtos

type ReportUpvoteRequestBody struct {
	ReportID string `json:"report_id"`
	UserID   string `json:"user_id"`
}

type ReportUpvoteReponseBody struct {
	ReportUpvotes uint64 `json:"upvote"`
}
