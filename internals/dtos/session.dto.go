package dtos

type SessionRequestBody struct {
	AccountID string `db:"account_id"`
	Token     string `db:"token"`
}
