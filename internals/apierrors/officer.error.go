package apierrors

import (
	"errors"
	"net/http"
)

var (
	ErrorOfficerFailedToCreate = &Error{Code: http.StatusConflict, Error: errors.New("Failed to create officer")}
	ErrorOfficerNotFound       = &Error{Code: http.StatusNotFound, Error: errors.New("Officer not found")}
)
