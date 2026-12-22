package dtos

import "time"

type UserRequestBody struct {
	AccountId          string  `json:"account_id"`
	Fullname           *string `json:"fullname"`
	Phone              string  `json:"phone"`
	NIK                string  `json:"nik"`
	Avatar             *string `json:"avatar"`
	EmailDispatch      bool    `json:"email_dispatch"`
	SMSDispatch        bool    `json:"sms_dispatch"`
	WeeklySubscription bool    `json:"weekly_subscription"`
}

type UserResponseBody struct {
	ID                 string              `json:"id"`
	Account            AccountResponseBody `json:"account"`
	Fullname           *string             `json:"fullname"`
	Phone              string              `json:"phone"`
	NIK                string              `json:"nik"`
	Avatar             *string             `json:"avatar"`
	EmailDispatch      bool                `json:"email_dispatch"`
	SMSDispatch        bool                `json:"sms_dispatch"`
	WeeklySubscription bool                `json:"weekly_subscription"`
	UpdatedAt          *time.Time          `json:"updated_at"`
}
