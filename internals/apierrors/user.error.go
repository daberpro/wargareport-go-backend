package apierrors

import (
	"errors"
	"net/http"
)

var (
	ErrorUserFailedToCreate = &Error{Code: http.StatusConflict, Error: errors.New("Failed to create user")}
	ErrorUserNotFound       = &Error{Code: http.StatusNotFound, Error: errors.New("User not found")}
)
