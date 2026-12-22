package apierrors

import (
	"errors"
	"net/http"
)

var (
	ErrorCategoryFailedToCreate = &Error{Code: http.StatusConflict, Error: errors.New("Failed to add new category")}
	ErrorCategoryNotFound       = &Error{Code: http.StatusNotFound, Error: errors.New("Category not found")}
)
