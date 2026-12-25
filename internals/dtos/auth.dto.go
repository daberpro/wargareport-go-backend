package dtos

type AuthRequestBody struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type AuthResponseBody struct {
	Token string `json:"token"`
}
