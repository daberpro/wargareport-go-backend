package apierrors

import (
	"errors"
	"net/http"
)

var (
	ErrorReportFailedToCreate = &Error{Code: http.StatusConflict, Error: errors.New("Failed to create report")}
	ErrorReportNotFound       = &Error{Code: http.StatusNotFound, Error: errors.New("Report not found")}
)
