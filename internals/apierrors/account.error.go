package apierrors

import (
	"errors"
	"net/http"
)

var (
	ErrorAccountNotFound       = &Error{Code: http.StatusNotFound, Error: errors.New("Account not found")}
	ErrorAccountConflict       = &Error{Code: http.StatusConflict, Error: errors.New("Email already used")}
	ErrorAccountFailedValidate = &Error{Code: http.StatusUnauthorized, Error: errors.New("Password or email might be wrong")}
)
