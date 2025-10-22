package customerr

import (
	"strconv"

	constant "github.com/Phase-R/Phase-R-backend/common/constants"
	"github.com/go-chassis/openlog"
)

// CodedError is a custom error type that includes an error code, message, and optional underlying error.
type CodedError struct {
	Code    string // Custom error code
	Message string // Human-readable message
	Err     error  // Optional wrapped error
}

// Error implements the error interface.
// It returns the wrapped error's message if available; otherwise, it returns the custom message.
func (e *CodedError) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}
	return e.Message
}

// New creates a new CodedError with the specified code and message.
func New(code string, message string) *CodedError {
	return &CodedError{Code: code, Message: message}
}

// Wrap wraps an existing error into a CodedError with the specified code.
func Wrap(code string, err error) *CodedError {
	return &CodedError{Code: code, Message: err.Error(), Err: err}
}

// ErrorHandler generates a standardized HTTP response object based on error code and language.
//
// Parameters:
//   - errcode: string representation of error code defined in constant.Errorcodes
//   - response: payload to include in the response
//   - totalcount: total records or items involved (for pagination, etc.)
//   - language: preferred language key for message translation
//
// Returns:
//   - constant.HTTPResponse object with localized message, status code, and optional data
func ErrorHandler(errcode string, response interface{}, totalcount int64, language string) constant.HTTPResponse {
	if language == "" {
		language = "en"
	}

	// Get error details from constant map
	ErrDetails := constant.Errorcodes[errcode].(map[string]interface{})
	msg := ErrDetails[language].(string)
	statusStr := ErrDetails["status"].(string)

	// Convert status to int
	status, err := strconv.ParseInt(statusStr, 10, 64)
	if err != nil {
		openlog.Error(err.Error())
		return constant.HTTPResponse{Msg: constant.InternalServerError, Status: 500}
	}

	// Convert error code to int
	code, err := strconv.ParseInt(errcode, 10, 64)
	if err != nil {
		openlog.Error(err.Error())
		return constant.HTTPResponse{Msg: constant.InternalServerError, Status: 500}
	}

	return constant.HTTPResponse{
		Msg:        msg,
		Status:     int(status),
		Data:       response,
		TotalCount: totalcount,
		ErrorCode:  code,
	}
}

// CustomErrorHandler is like ErrorHandler but allows for dynamic formatting of error messages.
//
// Parameters:
//   - errcode: error code as a string
//   - response: optional data to include in the response
//   - totalcount: additional count metadata
//   - language: message language code (e.g., "en", "fr")
//   - formater: function to dynamically modify the error message (e.g., with placeholders)
//
// Returns:
//   - constant.HTTPResponse with formatted message and appropriate status
func CustomErrorHandler(errcode string, response interface{}, totalcount int64, language string, formater func(string) string) constant.HTTPResponse {
	if language == "" {
		language = "en"
	}

	ErrDetails := constant.Errorcodes[errcode].(map[string]interface{})
	msg := ErrDetails[language].(string)

	// Apply message formatting if provided
	if formater != nil {
		msg = formater(msg)
	}

	statusStr := ErrDetails["status"].(string)
	status, err := strconv.ParseInt(statusStr, 10, 64)
	if err != nil {
		openlog.Error(err.Error())
		return constant.HTTPResponse{Msg: constant.InternalServerError, Status: 500}
	}

	code, err := strconv.ParseInt(errcode, 10, 64)
	if err != nil {
		openlog.Error(err.Error())
		return constant.HTTPResponse{Msg: constant.InternalServerError, Status: 500}
	}

	return constant.HTTPResponse{
		Msg:        msg,
		Data:       response,
		TotalCount: totalcount,
		Status:     int(status),
		ErrorCode:  code,
	}
}
