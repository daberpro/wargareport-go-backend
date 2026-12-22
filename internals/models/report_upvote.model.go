package models

type ReportUpvote struct {
	ReportID string `db:"report_id"`
	UserID   string `db:"user_id"`
}

type ReportUpvoteCounts struct {
	TotalUpvote uint64 `db:"total_upvote"`
}
