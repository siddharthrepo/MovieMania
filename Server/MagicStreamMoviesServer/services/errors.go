package services

// CustomError is a custom error type for service errors
type CustomError struct {
	Code    string
	Message string
}

func (e *CustomError) Error() string {
	return e.Message
}

func NewCustomError(code string, message string) *CustomError {
	return &CustomError{Code: code, Message: message}
}
