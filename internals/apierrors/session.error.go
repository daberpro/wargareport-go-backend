package apierrors

import (
	"errors"
	"net/http"
)

var (
	ErrorSessionFailedToCreate = &Error{Code: http.StatusConflict, Error: errors.New("Failed to create session")}
	ErrorSessionNotFound       = &Error{Code: http.StatusNotFound, Error: errors.New("Session not found")}
)
