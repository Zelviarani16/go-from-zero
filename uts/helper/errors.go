package helper

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
)

type AppError struct {
	Status  int
	Message string
	Errors  map[string][]string
	cause   error
}

func (e *AppError) Error() string {
	if e.cause != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.cause)
	}
	return e.Message
}
func (e *AppError) Unwrap() error { return e.cause }

type ErrorResponse struct {
	Success bool                `json:"success"`
	Message string              `json:"message"`
	Errors  map[string][]string `json:"errors,omitempty"`
}

func BadRequest(message string) *AppError {
	return &AppError{Status: fiber.StatusBadRequest, Message: message}
}
func Unauthorized(message string) *AppError {
	return &AppError{Status: fiber.StatusUnauthorized, Message: message}
}
func Forbidden(message string) *AppError {
	return &AppError{Status: fiber.StatusForbidden, Message: message}
}
func NotFound(message string) *AppError {
	return &AppError{Status: fiber.StatusNotFound, Message: message}
}
func Conflict(message string) *AppError {
	return &AppError{Status: fiber.StatusConflict, Message: message}
}
func TooManyRequests(message string) *AppError {
	return &AppError{Status: fiber.StatusTooManyRequests, Message: message}
}

func Validation(errs map[string][]string) *AppError {
	return &AppError{Status: fiber.StatusUnprocessableEntity, Message: "Validasi gagal", Errors: errs}
}

func Internal(cause error) *AppError {
	return &AppError{Status: fiber.StatusInternalServerError, Message: "Terjadi kesalahan pada server", cause: cause}
}
