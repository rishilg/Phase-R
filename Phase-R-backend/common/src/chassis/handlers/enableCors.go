/**
 * Sample Chassis Handler to enable CORS headers for HTTP responses.
 *
**/

package chassishandlers

import (
	"fmt"
	"net/http"

	"github.com/emicklei/go-restful"
	"github.com/go-chassis/go-chassis/v2/core/handler"
	"github.com/go-chassis/go-chassis/v2/core/invocation"
	"github.com/go-chassis/openlog"
)

// HName defines the handler name used for registration.
const HName = "Enable-Cors"

// EnableCorsHanldlerHandler implements a chassis handler to set CORS headers.
type EnableCorsHanldlerHandler struct{}

// Register the handler on package initialization.
func init() { _ = handler.RegisterHandler(HName, new) }

// new creates and returns a new instance of EnableCorsHanldlerHandler.
func new() handler.Handler { return &EnableCorsHanldlerHandler{} }

// Name returns the name of the handler.
func (h *EnableCorsHanldlerHandler) Name() string { return HName }

// Handle sets CORS-related headers on HTTP response and proceeds to the next handler.
// It supports both net/http ResponseWriter and restful.Response as response types.
func (h *EnableCorsHanldlerHandler) Handle(chain *handler.Chain, inv *invocation.Invocation, cb invocation.ResponseCallBack) {
	// Extract the response writer from the invocation reply.
	var resp *http.ResponseWriter
	if r, ok := inv.Reply.(*http.ResponseWriter); ok {
		resp = r
	} else if r, ok := inv.Reply.(*restful.Response); ok {
		resp = &r.ResponseWriter
	} else {
		openlog.Error(fmt.Sprintf("this handler only works for HTTP protocol, wrong response type: %T", inv.Reply))
		return
	}

	// Set CORS headers to allow cross-origin requests from any domain.
	(*resp).Header().Set("Access-Control-Allow-Origin", "*")
	(*resp).Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
	(*resp).Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type, application/json , Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")
	(*resp).Header().Set("Access-Control-Allow-Credentials", "true")

	// Proceed with the next handler in the chain.
	chain.Next(inv, cb)
}
