package apierrors

import (
	"errors"
	"net/http"
)

var (
	ErrorAgencyFailedToCreate = &Error{Code: http.StatusConflict, Error: errors.New("Failed to add new agency")}
	ErrorAgencyNotFound       = &Error{Code: http.StatusConflict, Error: errors.New("Failed to add new agency")}
)
