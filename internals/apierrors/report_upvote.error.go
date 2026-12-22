package apierrors

import (
	"errors"
	"net/http"
)

var (
	ErrorReportUpvoteFailedToCreate = &Error{Code: http.StatusConflict, Error: errors.New("Failed to create report upvote")}
	ErrorReportUpvoteNotFound       = &Error{Code: http.StatusNotFound, Error: errors.New("Report upvote not found")}
)
