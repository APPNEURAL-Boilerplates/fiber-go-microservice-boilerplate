package common

import "fmt"

type AppError struct {
	Status  int
	Code    string
	Message string
}

func (e *AppError) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func NotFound(message string) error {
	return &AppError{Status: 404, Code: "NOT_FOUND", Message: message}
}

func BadRequest(message string) error {
	return &AppError{Status: 400, Code: "BAD_REQUEST", Message: message}
}

func Validation(message string, details any) error {
	return &AppError{Status: 422, Code: "VALIDATION_ERROR", Message: message}
}

func Internal(message string) error {
	return &AppError{Status: 500, Code: "INTERNAL_ERROR", Message: message}
}

func ToAppError(err error) *AppError {
	if appErr, ok := err.(*AppError); ok {
		return appErr
	}
	return &AppError{Status: 500, Code: "INTERNAL_ERROR", Message: "Internal server error"}
}
