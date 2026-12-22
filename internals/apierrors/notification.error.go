package apierrors

import (
	"errors"
	"net/http"
)

var (
	ErrorNotificationFailedToCreate = &Error{Code: http.StatusConflict, Error: errors.New("Failed to create notification")}
	ErrorNotificationNotFound       = &Error{Code: http.StatusNotFound, Error: errors.New("Notification not found")}
)
