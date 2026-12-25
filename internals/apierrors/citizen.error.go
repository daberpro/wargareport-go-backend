package apierrors

import (
	"errors"
	"net/http"
)

var (
	ErrorCitizenFailedToCreate = &Error{Code: http.StatusConflict, Error: errors.New("Failed to create user")}
	ErrorCitizenNotFound       = &Error{Code: http.StatusNotFound, Error: errors.New("Citizen not found")}
)
