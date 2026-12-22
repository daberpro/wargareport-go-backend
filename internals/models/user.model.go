package models

import (
	"time"
)

type User struct {
	ID                 string     `db:"id"`
	Account            Account    `db:"account_id"`
	Fullname           *string    `db:"fullname"`
	Phone              string     `db:"phone"`
	NIK                string     `db:"nik"`
	Avatar             *string    `db:"avatar"`
	EmailDispatch      bool       `db:"email_dispatch"`
	SMSDispatch        bool       `db:"sms_dispatch"`
	WeeklySubscription bool       `db:"weekly_subscription"`
	UpdatedAt          *time.Time `db:"updated_at"`
}
