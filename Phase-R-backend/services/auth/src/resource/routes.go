package resource

import (
	"net/http"

	"github.com/Phase-R/Phase-R-backend/services/auth/common"
	"github.com/Phase-R/Phase-R-backend/services/auth/service"
	"github.com/go-chassis/go-chassis/v2/server/restful"
)

// Resources holds the auth service interface.
type Resources struct {
	s service.AuthServiceInterface
}

// Inject injects the AuthServiceInterface into Resources.
func (r *Resources) Inject(s service.AuthServiceInterface) {
	r.s = s
}

// URLPatterns returns the route definitions for the auth endpoints.
func (r *Resources) URLPatterns() []restful.Route {
	return []restful.Route{
		{Method: http.MethodPost, Path: common.BaseURL + "/user", ResourceFunc: r.SignUp, Consumes: []string{"application/json"}, Produces: []string{"application/json"}},
		{Method: http.MethodPost, Path: common.BaseURL + "/user/login", ResourceFunc: r.Login, Consumes: []string{"application/json"}, Produces: []string{"application/json"}},
		{Method: http.MethodPost, Path: common.BaseURL + "/user/{uid}/logout", ResourceFunc: r.Logout, Consumes: []string{"application/json"}, Produces: []string{"application/json"}},
		{Method: http.MethodGet, Path: common.BaseURL + "/user/token-auth", ResourceFunc: r.TokenAuth, Consumes: []string{"application/json"}, Produces: []string{"application/json"}},
		{Method: http.MethodGet, Path: common.BaseURL + "/user/{uid}/token-refresh", ResourceFunc: r.RefreshToken, Consumes: []string{"application/json"}, Produces: []string{"application/json"}},
		{Method: http.MethodGet, Path: common.BaseURL + "/oAuth", ResourceFunc: r.OAthu2SignUp, Consumes: []string{"application/json"}, Produces: []string{"application/json"}},
		{Method: http.MethodGet, Path: common.BaseURL + "/oAuth/callback", ResourceFunc: r.GoogleSignUpCallBack, Consumes: []string{"application/json"}, Produces: []string{"application/json"}},
		{Method: http.MethodGet, Path: common.BaseURL + "/oAuth/login", ResourceFunc: r.OAthu2SignIn, Consumes: []string{"application/json"}, Produces: []string{"application/json"}},
		{Method: http.MethodGet, Path: common.BaseURL + "/oAuth/login/callback", ResourceFunc: r.GoogleSignInCallBack, Consumes: []string{"application/json"}, Produces: []string{"application/json"}},
	}
}
