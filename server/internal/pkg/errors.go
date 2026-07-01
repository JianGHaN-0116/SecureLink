package pkg

import "fmt"

// AppError 应用错误
type AppError struct {
	Code    int
	Message string
	Err     error
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%d] %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("[%d] %s", e.Code, e.Message)
}

func (e *AppError) Unwrap() error {
	return e.Err
}

// 预定义错误码
const (
	ErrCodeInvalidInput      = 40001
	ErrCodeUnauthorized      = 40101
	ErrCodeTokenExpired      = 40102
	ErrCodeInvalidToken      = 40103
	ErrCodeForbidden         = 40301
	ErrCodeNotFound          = 40401
	ErrCodeUserExists        = 40901
	ErrCodeDeviceExists      = 40902
	ErrCodeFriendExists      = 40903
	ErrCodeGroupExists       = 40904
	ErrCodeInternalError     = 50001
	ErrCodeDatabaseError     = 50002
	ErrCodeRedisError        = 50003
	ErrCodeFileError         = 50004
	ErrCodeCryptoError       = 50005
	ErrCodeRateLimitExceeded = 42901
)

// NewAppError 创建应用错误
func NewAppError(code int, message string, err error) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}

// 预定义错误
var (
	ErrInvalidInput      = &AppError{Code: ErrCodeInvalidInput, Message: "invalid input"}
	ErrUnauthorized      = &AppError{Code: ErrCodeUnauthorized, Message: "unauthorized"}
	ErrTokenExpired      = &AppError{Code: ErrCodeTokenExpired, Message: "token expired"}
	ErrInvalidToken      = &AppError{Code: ErrCodeInvalidToken, Message: "invalid token"}
	ErrForbidden         = &AppError{Code: ErrCodeForbidden, Message: "forbidden"}
	ErrNotFound          = &AppError{Code: ErrCodeNotFound, Message: "not found"}
	ErrUserExists        = &AppError{Code: ErrCodeUserExists, Message: "user already exists"}
	ErrInternalError     = &AppError{Code: ErrCodeInternalError, Message: "internal server error"}
	ErrRateLimitExceeded = &AppError{Code: ErrCodeRateLimitExceeded, Message: "rate limit exceeded"}
)
