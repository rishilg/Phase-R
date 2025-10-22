package constant

import "gorm.io/gorm"

// HTTPResponse defines the standardized structure for HTTP API responses.
//
// Fields:
// - Msg: a descriptive message about the response or error.
// - Status: HTTP status code (e.g., 200, 400, 500).
// - Data: the payload or data returned with the response, can be any type.
// - TotalCount: optional count of total items, useful in paginated responses.
// - ErrorCode: numeric application-specific error code for clients to handle.
type HTTPResponse struct {
	Msg        string `json:"_msg"`
	Status     int    `json:"_status"`
	Data       any    `json:"_data"`
	TotalCount int64  `json:"_totalcount"`
	ErrorCode  int64  `json:"_errorcode"`
}

// InternalServerError is a common message used for unexpected server errors.
const (
	InternalServerError = "Internal server error"

	// OAuth2 Providers constants for external authentication services.
	GoogleProvider = "google"
)

var (
	// Errorcodes maps string error codes to detailed error information.
	// This map is typically populated during application initialization.
	Errorcodes = make(map[string]any)

	// NoTx is a semantic alias representing the absence of a GORM database transaction.
	// It can be used in places where a transaction is optional or not required.
	NoTx *gorm.DB = nil
)
