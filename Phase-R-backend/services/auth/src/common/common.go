package common

import (
	"time"

	"github.com/Phase-R/Phase-R-backend/services/auth/domain"
	"github.com/go-chassis/openlog"
	"github.com/golang-jwt/jwt"
	"golang.org/x/crypto/bcrypt"
)

// HashPassword hashes the given plain-text password using bcrypt algorithm with default cost.
// Returns the bcrypt hashed password as a string or an error if hashing fails.
// Returns an error if the input password is empty.
func HashPassword(password string) (string, error) {
	if password == "" {
		return "", ErrEmptyPassword
	}
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashedBytes), nil
}

// VerifyPassword compares a plain-text password with a bcrypt hashed password.
// Returns true if the password matches the hashed password, false otherwise.
func VerifyPassword(plainPassword, hashedPassword string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(plainPassword))
	return err == nil
}

// SignedDetails represents the custom JWT claims for user authentication.
// Embeds the standard JWT claims and adds user-specific fields such as Username, UID, and UserType.
type SignedDetails struct {
	Username string
	UID      string
	UserType string
	jwt.StandardClaims
}

// NewSignedDetails creates a new SignedDetails instance from a domain.User object.
// (Currently returns an empty struct; implementation can be extended as needed.)
func NewSignedDetails(user *domain.User) *SignedDetails {
	return &SignedDetails{}
}

// GenerateAllTokens generates a pair of JWT tokens (access token and refresh token) for the given user.
// The access token is valid for 24 hours, and the refresh token is valid for 168 hours (7 days).
// Returns a Token object containing both tokens or an error if token generation fails.
func GenerateAllTokens(user domain.User) (tokenObj *domain.Token, err error) {
	tokenObj = domain.NewTokenObj()

	// Define access token claims
	claims := &SignedDetails{
		Username: user.Username,
		UserType: user.Role,
		UID:      user.ID,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: time.Now().UTC().Add(24 * time.Hour).Unix(),
		},
	}

	// Define refresh token claims with longer expiry
	refreshClaims := &SignedDetails{
		Username: user.Username,
		UserType: user.Role,
		UID:      user.ID,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: time.Now().UTC().Add(168 * time.Hour).Unix(),
		},
	}

	// Generate access token signed with secret key
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(SecretyKey))
	if err != nil {
		openlog.Error("Token generation error: " + err.Error())
		return
	}
	tokenObj.SetAccessToken(token)

	// Generate refresh token signed with secret key
	refreshToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims).SignedString([]byte(SecretyKey))
	if err != nil {
		openlog.Error("Refresh token generation error: " + err.Error())
		return
	}
	tokenObj.SetRefreshToken(refreshToken)

	return tokenObj, nil
}
