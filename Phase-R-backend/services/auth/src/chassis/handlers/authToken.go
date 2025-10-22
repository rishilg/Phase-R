package chassishandlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/Phase-R/Phase-R-backend/common/database"
	"github.com/Phase-R/Phase-R-backend/services/auth/common"
	"github.com/Phase-R/Phase-R-backend/services/auth/model"
	"github.com/emicklei/go-restful"
	"github.com/go-chassis/go-chassis/v2/core/handler"
	"github.com/go-chassis/go-chassis/v2/core/invocation"
	"github.com/go-chassis/openlog"
	"github.com/golang-jwt/jwt"
	"gorm.io/gorm"
)

// Authentication implements a Go-Chassis handler for JWT token authentication.
type Authentication struct{}

// init registers the Authentication handler with the Go-Chassis framework during package initialization.
func init() {
	_ = handler.RegisterHandler("Authentication_Handler", AuthenticationHandler)
}

// AuthenticationHandler returns a new instance of the Authentication handler.
func AuthenticationHandler() handler.Handler {
	return &Authentication{}
}

// Name returns the name of the handler as registered in the chain.
func (h *Authentication) Name() string {
	return "Authentication_Handler"
}

// Handle is the core handler function that intercepts requests to perform JWT token validation.
// It supports both net/http.Request and go-restful.Request request types.
func (h *Authentication) Handle(chain *handler.Chain, inv *invocation.Invocation, cb invocation.ResponseCallBack) {
	openlog.Info("validating token")

	// Extract HTTP request from invocation arguments
	var req *http.Request
	if r, ok := inv.Args.(*http.Request); ok {
		req = r
	} else if r, ok := inv.Args.(*restful.Request); ok {
		req = r.Request
	} else {
		openlog.Error("invalid request type")
		return
	}

	// Extract HTTP response writer from invocation reply
	var resp *http.ResponseWriter
	if r, ok := inv.Reply.(*http.ResponseWriter); ok {
		resp = r
	} else if r, ok := inv.Reply.(*restful.Response); ok {
		resp = &r.ResponseWriter
	} else {
		openlog.Error("invalid response writer type")
		return
	}

	// Set the Content-Type header for the response to JSON
	(*resp).Header().Set("Content-Type", "application/json; charset=utf-8")

	// Skip token validation for APIs that are exempted (e.g., login/signup)
	if !common.AuthorizationDisabledAPIList[inv.OperationID] {
		// Retrieve JWT token from request header or cookies
		token := getToken(inv.OperationID, req)
		if token == "" {
			writeErrorResponse(resp, http.StatusUnauthorized, "Missing token", nil, 0)
			return
		}

		// Parse and validate JWT token with expected claims
		tokenDetails, err := jwt.ParseWithClaims(token, &common.SignedDetails{}, func(token *jwt.Token) (any, error) {
			return []byte(common.SecretyKey), nil
		})
		if err != nil {
			openlog.Error("token parse error: " + err.Error())
			writeErrorResponse(resp, http.StatusUnauthorized, "Invalid token", nil, 0)
			return
		}

		// Extract claims and verify token validity
		claims, ok := tokenDetails.Claims.(*common.SignedDetails)
		if !ok || !tokenDetails.Valid {
			writeErrorResponse(resp, http.StatusUnauthorized, "Invalid token claims", nil, 0)
			return
		}

		// Check if token has expired
		if claims.ExpiresAt < time.Now().Unix() {
			writeErrorResponse(resp, http.StatusUnauthorized, "Token expired", nil, 0)
			return
		}

		// Verify that the token is associated with an existing user
		if err := checkTokenAssociatedUser(claims); err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				// User record not found; treat as invalid token
				openlog.Error("user not found")
				writeErrorResponse(resp, http.StatusUnauthorized, "Invalid token", nil, 0)
				return
			}
			// Other database or internal errors
			writeErrorResponse(resp, http.StatusInternalServerError, "Internal Server Error", nil, 0)
			return
		}
	}

	// If all validations pass or are skipped, proceed to next handler in the chain
	chain.Next(inv, cb)
}

// getToken retrieves the JWT token string from request headers or cookies.
// Special handling is done for the "RefreshToken" operation to look for "refresh-token" header.
func getToken(operationID string, req *http.Request) string {
	tokenKey := "token"
	if operationID == "RefreshToken" {
		tokenKey = "refresh-token"
	}

	// Attempt to read token from request header
	token := req.Header.Get(tokenKey)
	if token == "" {
		// If token not found in header, check cookies
		cookie, err := req.Cookie("token")
		if err != nil {
			token = ""
		} else {
			token = string(cookie.Value)
		}
	}

	return token
}

// checkTokenAssociatedUser verifies that the user referenced by token claims exists in the database.
func checkTokenAssociatedUser(tClaims *common.SignedDetails) error {
	db := database.GetDatabase().Instance

	var user model.User
	// Query user by ID and username from token claims
	if err := db.Where("id = ? AND username = ?", tClaims.UID, tClaims.Username).First(&user).Error; err != nil {
		return err // Returns gorm.ErrRecordNotFound or other DB errors
	}

	return nil // User found and valid
}

// writeErrorResponse writes a JSON error response to the client.
func writeErrorResponse(resp *http.ResponseWriter, status int, message string, data any, totalcount int) {
	if resp != nil {
		(*resp).WriteHeader(status)
		_ = json.NewEncoder(*resp).Encode(map[string]interface{}{
			"_msg":        message,
			"_status":     status,
			"_data":       data,
			"_totalcount": totalcount,
			"_errorcode":  000,
		})
	}
}
