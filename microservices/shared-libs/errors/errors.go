package errors

import (
	"fmt"
)

// AppError represents an application error
type AppError struct {
	Code      string
	Message   string
	Status    int
	Retryable bool
	Err       error
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *AppError) Unwrap() error {
	return e.Err
}

// Error constructors

func NewBAD_REQUEST(message string, err error) *AppError {
	return &AppError{
		Code:      "BAD_REQUEST",
		Message:   message,
		Status:    400,
		Retryable: false,
		Err:       err,
	}
}

func NewCONFLICT(message string, err error) *AppError {
	return &AppError{
		Code:      "CONFLICT",
		Message:   message,
		Status:    409,
		Retryable: false,
		Err:       err,
	}
}

func NewFORBIDDEN(message string, err error) *AppError {
	return &AppError{
		Code:      "FORBIDDEN",
		Message:   message,
		Status:    403,
		Retryable: false,
		Err:       err,
	}
}

func NewINTERNAL(message string, err error) *AppError {
	return &AppError{
		Code:      "INTERNAL",
		Message:   message,
		Status:    500,
		Retryable: true,
		Err:       err,
	}
}

func NewNOT_FOUND(message string, err error) *AppError {
	return &AppError{
		Code:      "NOT_FOUND",
		Message:   message,
		Status:    404,
		Retryable: false,
		Err:       err,
	}
}

func NewUNAUTHORIZED(message string, err error) *AppError {
	return &AppError{
		Code:      "UNAUTHORIZED",
		Message:   message,
		Status:    401,
		Retryable: false,
		Err:       err,
	}
}


// IsRetryable checks if an error is retryable
func IsRetryable(err error) bool {
	if appErr, ok := err.(*AppError); ok {
		return appErr.Retryable
	}
	return false
}
