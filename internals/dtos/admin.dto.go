package dtos

type AdminResponseBody struct {
	ID        string  `json:"id"`
	AccountId string  `json:"account_id"`
	Fullname  *string `json:"fullname"`
}
