package common

import "errors"

var (
	// BaseURL defines the base path prefix for all API endpoints.
	BaseURL = "/api"

	// Language specifies the default language for responses or localization.
	Language = "en"

	// SecretyKey is the secret key used for signing JWT tokens.
	// It must be set to a secure value before token generation or validation.
	SecretyKey = ""
)

// ErrEmptyPassword is returned when a password string is empty during hashing.
var ErrEmptyPassword = errors.New("password cannot be empty")

// AuthorizationDisabledAPIList defines a set of API operation IDs that bypass token authentication.
// These typically include login, signup, and OAuth callbacks where authorization is not required.
var AuthorizationDisabledAPIList map[string]bool = map[string]bool{
	"GoogleSignUpCallBack": true,
	"GoogleSignInCallBack": true,
	"SignUp":               true,
	"Login":                true,
	"OAthu2SignUp":         true,
	"OAthu2SignIn":         true,
}
