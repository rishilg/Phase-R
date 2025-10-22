package utils

import (
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"

	constant "github.com/Phase-R/Phase-R-backend/common/constants"

	"github.com/go-chassis/go-archaius"
	"github.com/go-chassis/go-chassis/pkg/util/fileutil"
	"github.com/go-chassis/go-chassis/v2/pkg/tool"
	"github.com/go-chassis/go-chassis/v2/server/restful"
	"github.com/go-chassis/openlog"
)

// WriterResponse writes a standardized error response to the HTTP context.
//
// It retrieves the error message and status code based on the provided error code and language.
// If parsing the status or error code fails, it logs the error and attempts to write the response again.
// The HTTP response is always sent with status code 400 along with a JSON body containing message, status, and error code.
func WriterResponse(context *restful.Context, errcode string, language string) {
	// Fetch error details from predefined error codes map
	ErrDetails := constant.Errorcodes[errcode].(map[string]interface{})
	Msg := ErrDetails[language].(string)
	Status := ErrDetails["status"].(string)

	// Parse the HTTP status code from string to int64
	status, err := strconv.ParseInt(Status, 10, 64)
	if err != nil {
		openlog.Error(err.Error())
		// Retry response writing if status parsing failed
		WriterResponse(context, errcode, language)
		return
	}

	// Parse the error code from string to int64
	code, err := strconv.ParseInt(errcode, 10, 64)
	if err != nil {
		openlog.Error(err.Error())
		// Retry response writing if code parsing failed
		WriterResponse(context, errcode, language)
		return
	}

	// Write HTTP response with JSON content-type and HTTP status 400
	_ = context.WriteHeaderAndJSON(400, constant.HTTPResponse{
		Msg:       Msg,
		Status:    int(status),
		ErrorCode: code,
	}, "application/json")
}

// Recover recovers from panics during HTTP request handling.
//
// If a panic occurs, it logs the panic message along with the stack trace,
// then writes a generic Internal Server Error (500) response to the client.
// Any error during response writing is also logged.
func Recover(context *restful.Context) {
	if r := recover(); r != nil {
		// Capture the stack trace starting 3 frames up the call stack
		stackTrace := tool.GetStackTrace(3)

		// Log the panic with its stack trace
		openlog.Error("handle request panic.", openlog.WithTags(openlog.Tags{
			"panic": r,
			"stack": stackTrace,
		}))

		// Prepare generic 500 Internal Server Error response
		res := constant.HTTPResponse{Msg: "Internal Server Error", Status: 500}

		openlog.Debug("panic recovered")

		// Attempt to write error response to client
		if err := context.WriteHeaderAndJSON(res.Status, res, "application/json"); err != nil {
			// Log if writing response fails
			openlog.Error("write response failed when handler panic.", openlog.WithTags(openlog.Tags{
				"err": err.Error(),
			}))
		}
	}
}

// LoadYAMLConfigs loads all YAML configuration files from the given directory using Archaius,
// excluding the default Go-Chassis configuration files listed below:
//   - chassis.yaml
//   - load_balancing.yaml
//   - rate_limiting.yaml
//   - microservice.yaml
//   - circuit_breaker.yaml
//   - lager.yaml
//   - tls.yaml
//   - monitoring.yaml
//   - auth.yaml
//   - tracing.yaml
//   - router.yaml
//
// It walks through the provided directory non-recursively (skipping all subdirectories),
// loading any `.yaml` or `.yml` file not in this excluded list via archaius.AddFile.
//
// Parameters:
//   - serviceName: name of the microservice (used to exclude generated Swagger YAML: <serviceName>.yaml).
//   - configDir: the directory path containing YAML configuration files.
//
// This function is intended for loading additional custom configuration files in a Go-Chassis
// project without reloading default chassis configs.
func LoadYAMLConfigs(serviceName, configDir string) error {
	excludedFiles := map[string]bool{
		fileutil.Global:        true,
		fileutil.LoadBalancing: true,
		fileutil.RateLimiting:  true,
		fileutil.Definition:    true,
		fileutil.Hystric:       true,
		fileutil.PaasLager:     true,
		fileutil.TLS:           true,
		fileutil.Monitoring:    true,
		fileutil.Auth:          true,
		fileutil.Tracing:       true,
		fileutil.Router:        true,
	}

	err := filepath.WalkDir(configDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			openlog.Error("failed to access path: " + path + " error: " + err.Error())
			return err
		}

		// Skip all subdirectories to avoid recursive loading
		if d.IsDir() && path != configDir {
			return fs.SkipDir
		}

		// Only process files (not directories)
		if !d.IsDir() {
			filename := strings.ToLower(filepath.Base(path))

			if excludedFiles[filename] {
				openlog.Info("skipping excluded file: " + filename)
				return nil
			}

			if strings.HasSuffix(filename, ".yaml") || strings.HasSuffix(filename, ".yml") {
				if err := archaius.AddFile(path); err != nil {
					openlog.Error("failed to load config file: " + path + " error: " + err.Error())
				} else {
					openlog.Info("successfully loaded config: " + path)
				}
			}
		}
		return nil
	})

	if err != nil {
		openlog.Error("error walking the config directory: " + err.Error())
		return err
	}

	return nil
}
