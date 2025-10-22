package service

import (
	"context"

	constants "github.com/Phase-R/Phase-R-backend/common/constants"
	"github.com/Phase-R/Phase-R-backend/services/auth/domain"
)

// AuthServiceInterface defines the contract for authentication-related operations.
// Any struct implementing this interface must provide these methods.
type AuthServiceInterface interface {
	SignUp(userDomainModel domain.UserCreateRequest, language string) constants.HTTPResponse
	Login(reqObj domain.LoginRequest, language string) constants.HTTPResponse
	Logout(UserID, language string) constants.HTTPResponse
	RefreshToken(UserID, language string) constants.HTTPResponse
	IdentitySignUpAndSignInAuthURL(provider, state, language string, isSignUp bool) constants.HTTPResponse
	IdentitySignUpCallback(ctx context.Context, provider, code, state, language string) constants.HTTPResponse
	IdentitySignInCallback(ctx context.Context, provider, code, state, language string) constants.HTTPResponse
}
