package dtos

import "time"

type SessionRequestBody struct {
	AccountID string    `json:"account_id"`
	Token     string    `json:"token"`
	CreatedAt time.Time `json:"created_at"`
	ExpiredAt time.Time `json:"expired_at"`
}

type SessionResponseBody struct {
	ID        string              `json:"id"`
	Account   AccountResponseBody `json:"account"`
	Token     string              `json:"token"`
	CreatedAt time.Time           `json:"created_at"`
	ExpiredAt time.Time           `json:"expired_at"`
}
