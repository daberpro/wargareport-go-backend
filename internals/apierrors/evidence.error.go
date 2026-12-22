package apierrors

import (
	"errors"
	"net/http"
)

var (
	ErrorEvidenceFailedToCreate = &Error{Code: http.StatusConflict, Error: errors.New("Failed to add new evidence")}
	ErrorEvidenceNotFound       = &Error{Code: http.StatusNotFound, Error: errors.New("Evidence not found")}
)
