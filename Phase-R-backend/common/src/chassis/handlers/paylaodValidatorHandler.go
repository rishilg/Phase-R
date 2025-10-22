/**
 * Payload Validator Handler for Go-Chassis
 *
 * This handler validates incoming HTTP request payloads against JSON schemas.
 * It supports both net/http and go-restful request types.
 * If the payload does not conform to the defined schema, it responds with a 400 error.
 *
**/

package chassishandlers

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"

	constant "github.com/Phase-R/Phase-R-backend/common/constants"
	"github.com/emicklei/go-restful"
	"github.com/go-chassis/go-archaius"
	"github.com/go-chassis/go-chassis/v2/core/handler"
	"github.com/go-chassis/go-chassis/v2/core/invocation"
	"github.com/go-chassis/openlog"
	"github.com/xeipuuv/gojsonschema"
)

// Name is the registered handler name for the PayloadValidatorHandler.
const Name = "Payload-Validator"

// PayloadValidatorHandler implements a chassis handler that validates request payloads against JSON schemas.
type PayloadValidatorHandler struct{}

// init registers the handler during package initialization.
func init() {
	_ = handler.RegisterHandler(Name, New)
}

// New creates and returns a new instance of PayloadValidatorHandler.
func New() handler.Handler {
	return &PayloadValidatorHandler{}
}

// Name returns the registered handler name.
func (h *PayloadValidatorHandler) Name() string {
	return Name
}

// Handle is invoked for each request and performs JSON schema validation on the payload.
// Supports HTTP requests of type net/http.Request or restful.Request.
func (h *PayloadValidatorHandler) Handle(chain *handler.Chain, inv *invocation.Invocation, cb invocation.ResponseCallBack) {
	// Extract the HTTP request object from invocation arguments.
	var req *http.Request
	switch r := inv.Args.(type) {
	case *http.Request:
		req = r
	case *restful.Request:
		req = r.Request
	default:
		openlog.Error(fmt.Sprintf("this handler only works for HTTP protocol, wrong request type: %T", inv.Args))
		return
	}

	// Read the entire request body for validation.
	payloadBytes, err := io.ReadAll(req.Body)
	if err != nil {
		openlog.Error("failed to read request body: " + err.Error())
		return
	}
	// Restore the original io.ReadCloser so the request body can be read again downstream.
	req.Body = io.NopCloser(bytes.NewBuffer(payloadBytes))

	openlog.Debug("Received request to " + inv.URLPath)

	// Retrieve the JSON schema file path configured for the operation.
	schemaPath := getSchema(inv.OperationID)

	openlog.Info("Operation ID: " + inv.OperationID)
	openlog.Info("Schema path: " + schemaPath)

	// If no schema is configured, skip validation and continue.
	if schemaPath == "" {
		chain.Next(inv, func(r *invocation.Response) {
			cb(r)
		})
		return
	}

	// Extract the HTTP response writer from invocation reply.
	var resp *http.ResponseWriter
	switch r := inv.Reply.(type) {
	case *http.ResponseWriter:
		resp = r
	case *restful.Response:
		resp = &r.ResponseWriter
	default:
		openlog.Error(fmt.Sprintf("this handler only works for HTTP protocol, wrong response type: %T", inv.Reply))
		return
	}

	// Set Content-Type header for JSON response.
	(*resp).Header().Set("Content-Type", "application/json; charset=utf-8")

	// Load the JSON schema file.
	// #nosec G304
	schemaBytes, err := os.ReadFile(schemaPath)
	if err != nil {
		openlog.Error("failed to read schema file: " + err.Error())
		writeErrorResponse(resp, http.StatusInternalServerError, "Internal Server Error", nil, 0)
		cb(&invocation.Response{Err: err, Status: http.StatusInternalServerError})
		return
	}

	// Prepare loaders for schema and payload.
	schemaLoader := gojsonschema.NewBytesLoader(schemaBytes)
	documentLoader := gojsonschema.NewBytesLoader(payloadBytes)

	// Validate the payload against the JSON schema.
	result, err := gojsonschema.Validate(schemaLoader, documentLoader)
	if err != nil {
		openlog.Error("error during schema validation: " + err.Error())

		response := constant.HTTPResponse{
			Msg:        "Error 000: Please Contact Help Desk",
			Status:     http.StatusBadRequest,
			Data:       nil,
			TotalCount: 0,
			ErrorCode:  000,
		}
		respBytes, _ := json.Marshal(response)
		(*resp).WriteHeader(http.StatusBadRequest)
		_, _ = (*resp).Write(respBytes)

		cb(&invocation.Response{Err: errors.New(response.Msg), Status: http.StatusBadRequest, Result: response})
		return
	}

	if result.Valid() {
		// Payload is valid; proceed to the next handler.
		openlog.Info("Payload validation completed successfully")
		chain.Next(inv, cb)
		return
	}

	// Collect validation errors.
	validationErrors := make([]string, 0, len(result.Errors()))
	for _, desc := range result.Errors() {
		validationErrors = append(validationErrors, desc.String())
	}

	// Prepare the error response data.
	response := constant.HTTPResponse{
		Msg:        "Error 000: Please Contact Help Desk",
		Status:     http.StatusBadRequest,
		Data:       validationErrors,
		TotalCount: int64(len(validationErrors)),
		ErrorCode:  000,
	}
	respBytes, _ := json.Marshal(response)
	(*resp).WriteHeader(http.StatusBadRequest)
	_, _ = (*resp).Write(respBytes)

	// Optionally write error response via helper function.
	writeErrorResponse(resp, http.StatusBadRequest, response.Msg, validationErrors, len(validationErrors))

	cb(&invocation.Response{Err: errors.New(response.Msg), Status: http.StatusBadRequest, Result: response})

	openlog.Error("Schema validation errors", openlog.WithTags(openlog.Tags{"validationErrors": validationErrors}))
}

// getSchema returns the configured JSON schema file path for the given API operation.
// It fetches the schema path from Archaius configuration.
func getSchema(operationID string) string {
	return archaius.GetString(operationID, "")
}
