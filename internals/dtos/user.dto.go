package dtos

import "time"

type UserRequestBody struct {
	Account            AccountRequestBody `json:"account"`
	Fullname           string             `json:"fullname" binding:"required"`
	Phone              string             `json:"phone" binding:"e164"`
	NIK                string             `json:"nik" binding:"min=16,max=16,number"`
	EmailDispatch      bool               `json:"email_dispatch"`
	SMSDispatch        bool               `json:"sms_dispatch"`
	WeeklySubscription bool               `json:"weekly_subscription"`
}

type UserResponseBody struct {
	ID                 string              `json:"id"`
	Account            AccountResponseBody `json:"account"`
	Fullname           string              `json:"fullname"`
	Phone              string              `json:"phone"`
	NIK                string              `json:"nik"`
	EmailDispatch      bool                `json:"email_dispatch"`
	SMSDispatch        bool                `json:"sms_dispatch"`
	WeeklySubscription bool                `json:"weekly_subscription"`
	UpdatedAt          *time.Time          `json:"updated_at"`
}

type UserUpdateRequestBody struct {
	Fullname           string `json:"fullname" binding:"omitempty,max=255"`
	Phone              string `json:"phone" binding:"omitempty,e164"`
	EmailDispatch      bool   `json:"email_dispatch"`
	SMSDispatch        bool   `json:"sms_dispatch"`
	WeeklySubscription bool   `json:"weekly_subscription"`
}
