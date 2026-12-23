package dtos

type OfficerRequestBody struct {
	AccountId   string `json:"account_id"`
	Fullname    string `json:"fullname"`
	AgencyId    string `json:"agency_id"`
	BadgeNumber string `json:"badge_number"`
	Division    string `json:"division"`
}

type OfficerResponseBody struct {
	ID          string              `json:"id"`
	Account     AccountResponseBody `json:"account"`
	Fullname    string              `json:"fullname"`
	Agency      AgencyResponseBody  `json:"agency"`
	BadgeNumber string              `json:"badge_number"`
	Division    string              `json:"division"`
}
