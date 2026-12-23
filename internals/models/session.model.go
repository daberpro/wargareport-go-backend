package models

import (
	"time"
)

type Session struct {
	ID        string     `db:"id"`
	Account   Account    `db:"account_id"`
	Token     string     `db:"token"`
	CreatedAt time.Time  `db:"created_at"`
	ExpiredAt *time.Time `db:"expired_at"`
}
