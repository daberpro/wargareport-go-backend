package apierrors

import (
	"errors"
	"net/http"
)

var (
	ErrorInternalServer = &Error{Code: http.StatusInternalServerError, Error: errors.New("Internal server error")}
	ErrorNotFound       = &Error{Code: http.StatusInternalServerError, Error: errors.New("Not found")}
)
