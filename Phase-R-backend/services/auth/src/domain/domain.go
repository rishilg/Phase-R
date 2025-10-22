package domain

// UserCreateRequest represents the payload required to create a new user.
// It includes basic user details and optional fields for role, password, and federated user status.
type UserCreateRequest struct {
	ID            string `json:"id"`
	Username      string `json:"username"`
	Email         string `json:"email"`
	Role          string `json:"role,omitempty"`
	Password      string `json:"password,omitempty"`
	FederatedUser bool   `json:"federated_user,omitempty"`
}

// UserCreateResponse represents the response returned after successfully creating a user,
// typically containing the unique user ID.
type UserCreateResponse struct {
	ID string `json:"id"`
}

// LoginRequest defines the structure of the login payload.
// It supports authentication by username or email, with required password and optional role.
type LoginRequest struct {
	Username string `json:"username,omitempty"`
	Email    string `json:"email"`
	Role     string `json:"role,omitempty"`
	Password string `json:"password"`
}

// User defines the user model with fields used throughout the system,
// including authentication tokens and login state.
type User struct {
	ID            string `json:"id"`
	Username      string `json:"username"`
	Email         string `json:"email"`
	Role          string `json:"role"`
	FederatedUser bool   `json:"federated_user"`
	IsLogged      bool   `json:"is_logged"`     // Indicates if the user is currently logged in
	AccessToken   string `json:"access_token"`  // JWT access token for API authentication
	RefreshToken  string `json:"refresh_token"` // JWT refresh token for renewing access tokens
}

// Token encapsulates the access and refresh tokens associated with a user session,
// along with the user’s unique ID.
type Token struct {
	UserID       string `json:"user_id"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

// NewTokenObj creates and returns a pointer to a new empty Token instance.
func NewTokenObj() *Token { return &Token{} }

// SetAccessToken updates the Token’s AccessToken field if the new token differs from the current value.
func (t *Token) SetAccessToken(accessToken string) {
	if t.AccessToken != accessToken {
		t.AccessToken = accessToken
	}
}

// SetRefreshToken updates the Token’s RefreshToken field if the new token differs from the current value.
func (t *Token) SetRefreshToken(refreshToken string) {
	if t.RefreshToken != refreshToken {
		t.RefreshToken = refreshToken
	}
}

// SetUserID updates the Token’s UserID field if the new ID differs from the current value.
func (t *Token) SetUserID(ID string) {
	if t.UserID != ID {
		t.UserID = ID
	}
}
