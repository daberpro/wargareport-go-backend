package apierrors

import (
	"errors"
	"net/http"
)

var (
	ErrorMiddlewareFailedGetAccount = &Error{Code: http.StatusUnauthorized, Error: errors.New("Re-login please!")}
)
