package dtos

type Response struct {
	Message          string `json:"message"`
	Error            bool   `json:"error"`
	Data             any    `json:"data"`
	ValidationErrors any    `json:"validation_errors,omitempty"`
}
