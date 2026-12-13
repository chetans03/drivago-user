package apperror

import "net/http"

func BadRequest(code, msg string) *AppError {
	return &AppError{Code: code, Message: msg, HTTPStatus: http.StatusBadRequest}
}

func Unauthorized(code, msg string) *AppError {
	return &AppError{Code: code, Message: msg, HTTPStatus: http.StatusUnauthorized}
}

func Forbidden(code, msg string) *AppError {
	return &AppError{Code: code, Message: msg, HTTPStatus: http.StatusForbidden}
}

func NotFound(code, msg string) *AppError {
	return &AppError{Code: code, Message: msg, HTTPStatus: http.StatusNotFound}
}

func Conflict(code, msg string) *AppError {
	return &AppError{Code: code, Message: msg, HTTPStatus: http.StatusConflict}
}

func Internal(err error) *AppError {
	return &AppError{
		Code:       "INTERNAL_ERROR",
		Message:    "Something went wrong. Please try again.",
		HTTPStatus: http.StatusInternalServerError,
		Err:        err,
	}
}

func Validation(details map[string]interface{}) *AppError {
	return &AppError{
		Code:       "VALIDATION_FAILED",
		Message:    "One or more fields are invalid.",
		HTTPStatus: http.StatusUnprocessableEntity, // or 400
		Details:    details,
	}
}
