package dtos

type AuthRequestBody struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AuthResponseBody struct {
	Token string `json:"token"`
}
