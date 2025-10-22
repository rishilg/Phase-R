package chassishandlers

import (
	"encoding/json"
	"net/http"

	"github.com/Phase-R/Phase-R-backend/common/utils"
	"github.com/Phase-R/Phase-R-backend/services/auth/common"
	"github.com/emicklei/go-restful"
	"github.com/go-chassis/go-archaius"
	"github.com/go-chassis/go-chassis/v2/core/handler"
	"github.com/go-chassis/go-chassis/v2/core/invocation"
	"github.com/go-chassis/openlog"
)

// Authentication struct implements the handler.Handler interface for token-based authentication.
type Authentication struct{}

// Register the authentication handler with the name "Token-Auth" on package initialization.
func init() { _ = handler.RegisterHandler("Token-Auth", AuthenticationHandler) }

// AuthenticationHandler returns a new instance of the Authentication handler.
func AuthenticationHandler() handler.Handler { return &Authentication{} }

// Name returns the handler's name.
func (h *Authentication) Name() string { return "Token-Auth" }

// Handle performs token validation by calling the external auth service.
// If token validation succeeds, the request continues down the handler chain.
// Otherwise, it returns an unauthorized response.
func (h *Authentication) Handle(chain *handler.Chain, inv *invocation.Invocation, cb invocation.ResponseCallBack) {
	openlog.Info("validating token")

	// Extract the HTTP request from invocation arguments.
	var req *http.Request
	if r, ok := inv.Args.(*http.Request); ok {
		req = r
	} else if r, ok := inv.Args.(*restful.Request); ok {
		req = r.Request
	} else {
		openlog.Error("invalid request type")
		return
	}

	// Extract the HTTP response writer from invocation reply.
	var resp *http.ResponseWriter
	if r, ok := inv.Reply.(*http.ResponseWriter); ok {
		resp = r
	} else if r, ok := inv.Reply.(*restful.Response); ok {
		resp = &r.ResponseWriter
	} else {
		openlog.Error("invalid response writer type")
		return
	}

	// Set response Content-Type header for JSON response.
	(*resp).Header().Set("Content-Type", "application/json; charset=utf-8")

	// Prepare headers for token validation request to auth service.
	headers := map[string]string{
		"language": common.Language,
		"token":    getToken(inv.OperationID, req),
	}

	// Construct the auth service URL for token validation.
	url := archaius.GetString("token-auth", "http://auth/api/v1/") + "/auth/user/" + getUserID(req) + "/token-auth"

	// Call auth service to validate the token.
	rres, err := utils.GetClient("GET", url, headers, nil)
	if err != nil {
		openlog.Error("auth service request failed: " + err.Error())
		writeErrorResponse(resp, http.StatusUnauthorized, "Token validation failed", nil, 0)
		return
	}

	// Check auth service response status; reject if unauthorized or error.
	if status := int(rres["_status"].(float64)); status != 200 {
		writeErrorResponse(resp, status, rres["_msg"].(string), rres["_data"], 0)
		return
	}

	// Token is valid; proceed to the next handler in the chain.
	chain.Next(inv, cb)
}

// getToken extracts the token or refresh-token from request headers or cookies.
// Uses different header keys based on the OperationID (e.g., "RefreshToken").
func getToken(OperationID string, req *http.Request) string {
	tokenkey := "token"
	if OperationID == "RefreshToken" {
		tokenkey = "refresh-token"
	}

	// Attempt to get token from request header.
	token := req.Header.Get(tokenkey)
	if token == "" {
		// If not present in header, attempt to get token from cookie.
		cookie, err := req.Cookie("token")
		if err != nil {
			token = ""
		} else {
			token = string(cookie.Value)
		}
	}
	return token
}

// getUserID extracts the "uid" path parameter from the request.
func getUserID(req *http.Request) string { return req.PathValue("uid") }

// writeErrorResponse writes a JSON error response with specified status, message, data, and total count.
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
