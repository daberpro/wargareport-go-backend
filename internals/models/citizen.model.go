package models

import (
	"time"
)

type Citizen struct {
	ID                 string     `db:"id"`
	Fullname           string     `db:"fullname"`
	Phone              string     `db:"phone"`
	NIK                string     `db:"nik"`
	EmailDispatch      bool       `db:"email_dispatch"`
	SMSDispatch        bool       `db:"sms_dispatch"`
	WeeklySubscription bool       `db:"weekly_subscription"`
	UpdatedAt          *time.Time `db:"updated_at"`
	Account            Account
}
