package resource

import (
	"crypto/rand"
	"encoding/base64"
	"io"
	"net/http"
	"strings"

	constant "github.com/Phase-R/Phase-R-backend/common/constants"
	"github.com/Phase-R/Phase-R-backend/common/utils"
	"github.com/Phase-R/Phase-R-backend/services/auth/common"
	"github.com/Phase-R/Phase-R-backend/services/auth/domain"
	"github.com/go-chassis/go-chassis/v2/server/restful"
	"github.com/go-chassis/openlog"
)

// SignUp handles user registration requests.
func (r *Resources) SignUp(context *restful.Context) {
	openlog.Info("Got a request for signUp")
	defer utils.Recover(context)
	language := context.Req.Request.Header.Get("language")
	if language == "" {
		language = common.Language
	}
	var userDomain domain.UserCreateRequest
	if err := context.ReadEntity(&userDomain); err != nil {
		utils.WriterResponse(context, "101", language)
	}
	openlog.Debug("Body ", openlog.WithTags(openlog.Tags{"Payload": userDomain}))

	httpres := r.s.SignUp(userDomain, language)
	_ = context.WriteHeaderAndJSON(httpres.Status, httpres, "application/json")
}

// Login handles user login requests.
func (r *Resources) Login(context *restful.Context) {
	openlog.Info("Got a request for Login")
	defer utils.Recover(context)
	language := context.Req.Request.Header.Get("language")
	if language == "" {
		language = common.Language
	}
	var req domain.LoginRequest
	if err := context.ReadEntity(&req); err != nil {
		utils.WriterResponse(context, "107", language)
	}
	httpres := r.s.Login(req, language)
	_ = context.WriteHeaderAndJSON(httpres.Status, httpres, "application/json")
}

// Logout handles user logout requests.
func (r *Resources) Logout(context *restful.Context) {
	openlog.Info("Got a request for Login")
	defer utils.Recover(context)
	language := context.Req.Request.Header.Get("language")
	if language == "" {
		language = common.Language
	}
	userID := context.ReadPathParameter("uid")
	httpres := r.s.Logout(userID, language)
	_ = context.WriteHeaderAndJSON(httpres.Status, httpres, "application/json")
}

// RefreshToken handles token refresh requests.
func (r *Resources) RefreshToken(context *restful.Context) {
	openlog.Info("Got a request for RefreshToken")
	defer utils.Recover(context)
	language := context.Req.Request.Header.Get("language")
	if language == "" {
		language = common.Language
	}

	userID := context.ReadPathParameter("uid")

	httpres := r.s.RefreshToken(userID, language)
	_ = context.WriteHeaderAndJSON(httpres.Status, httpres, "application/json")
}

// TokenAuth handles token authentication checks.
func (r *Resources) TokenAuth(context *restful.Context) {
	openlog.Info("Got a request for TokenAuth")
	defer utils.Recover(context)
	_ = context.WriteHeaderAndJSON(http.StatusOK, nil, "application/json")
}

// OAthu2SignUp initiates OAuth2 signup flow.
func (r *Resources) OAthu2SignUp(context *restful.Context) {
	openlog.Info("Got a request for OAthu2SignUp")
	defer utils.Recover(context)
	language := context.Req.Request.Header.Get("language")
	if language == "" {
		language = common.Language
	}
	provider := strings.ToLower(context.ReadQueryParameter("provider"))
	state := context.ReadQueryParameter("state")
	if len(state) == 0 {
		nonceBytes := make([]byte, 64)
		_, err := io.ReadFull(rand.Reader, nonceBytes)
		if err != nil {
			_ = context.WriteHeaderAndJSON(http.StatusInternalServerError, err, "application/json")
		}
		state = base64.URLEncoding.EncodeToString(nonceBytes)
	}
	httpres := r.s.IdentitySignUpAndSignInAuthURL(provider, state, language, true)
	if httpres.Status == http.StatusTemporaryRedirect {
		http.Redirect(context.ReadResponseWriter(), context.ReadRestfulRequest().Request, httpres.Data.(string), httpres.Status)
	} else {
		_ = context.WriteHeaderAndJSON(httpres.Status, httpres, "application/json")
	}
}

// OAthu2SignIn initiates OAuth2 signin flow.
func (r *Resources) OAthu2SignIn(context *restful.Context) {
	openlog.Info("Got a request for OAthu2SignIn")
	defer utils.Recover(context)
	language := context.Req.Request.Header.Get("language")
	if language == "" {
		language = common.Language
	}
	provider := strings.ToLower(context.ReadQueryParameter("provider"))
	state := context.ReadQueryParameter("state")
	if len(state) == 0 {
		nonceBytes := make([]byte, 64)
		_, err := io.ReadFull(rand.Reader, nonceBytes)
		if err != nil {
			_ = context.WriteHeaderAndJSON(http.StatusInternalServerError, err, "application/json")
		}
		state = base64.URLEncoding.EncodeToString(nonceBytes)
	}
	httpres := r.s.IdentitySignUpAndSignInAuthURL(provider, state, language, false)
	if httpres.Status == http.StatusTemporaryRedirect {
		http.Redirect(context.ReadResponseWriter(), context.ReadRestfulRequest().Request, httpres.Data.(string), httpres.Status)
	} else {
		_ = context.WriteHeaderAndJSON(httpres.Status, httpres, "application/json")
	}
}

// GoogleSignUpCallBack handles Google OAuth2 signup callback.
func (r *Resources) GoogleSignUpCallBack(context *restful.Context) {
	openlog.Info("Got a request for GoogleSignUpCallBack")
	defer utils.Recover(context)
	language := context.Req.Request.Header.Get("language")
	if language == "" {
		language = common.Language
	}
	code := context.ReadQueryParameter("code")
	state := context.ReadQueryParameter("state")
	httpRes := r.s.IdentitySignUpCallback(context.Ctx, constant.GoogleProvider, code, state, language)
	_ = context.WriteHeaderAndJSON(httpRes.Status, httpRes, "application/json")
}

// GoogleSignInCallBack handles Google OAuth2 signin callback.
func (r *Resources) GoogleSignInCallBack(context *restful.Context) {
	openlog.Info("Got a request for GoogleSignInCallBack")
	defer utils.Recover(context)
	language := context.Req.Request.Header.Get("language")
	if language == "" {
		language = common.Language
	}
	code := context.ReadQueryParameter("code")
	state := context.ReadQueryParameter("state")
	httpRes := r.s.IdentitySignInCallback(context.Ctx, constant.GoogleProvider, code, state, language)
	_ = context.WriteHeaderAndJSON(httpRes.Status, httpRes, "application/json")
}
