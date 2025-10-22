package service

import (
	"context"
	"errors"

	constants "github.com/Phase-R/Phase-R-backend/common/constants"
	"github.com/Phase-R/Phase-R-backend/common/customerr"
	"github.com/Phase-R/Phase-R-backend/common/utils"
	"github.com/Phase-R/Phase-R-backend/services/auth/common"
	"github.com/Phase-R/Phase-R-backend/services/auth/domain"
	"github.com/Phase-R/Phase-R-backend/services/auth/model"
	repository "github.com/Phase-R/Phase-R-backend/services/auth/repository"
	"github.com/Phase-R/Phase-R-backend/services/auth/social"
	"github.com/go-chassis/go-archaius"
	"github.com/go-chassis/openlog"
	"golang.org/x/oauth2"
	"gorm.io/gorm"
)

// AuthService defines the authentication service structure
// It contains a repository interface and a social client for handling OAuth providers
type AuthService struct {
	rep          repository.AuthRepositortInterface
	socialClient *social.Client
}

// NewAuthService creates a new AuthService instance with the provided repository and social client
func NewAuthService(rep repository.AuthRepositortInterface, socialClient *social.Client) AuthServiceInterface {
	return &AuthService{rep, socialClient}
}

// IdentitySignUpAndSignInAuthURL generates the OAuth2 authentication URL for the given provider.
// Supports sign-up and sign-in flows, uses redirect URLs based on the operation.
func (s *AuthService) IdentitySignUpAndSignInAuthURL(provider, state, language string, isSignUp bool) constants.HTTPResponse {
	var url, redirectURL string
	if provider == constants.GoogleProvider {
		if isSignUp {
			redirectURL = archaius.GetString("oauth2.google_signup_callback", "http://localhost:5055/api/v1/auth/oAuth/callback")
		} else {
			redirectURL = archaius.GetString("oauth2.google_signin_callback", "http://localhost:5055/api/v1/auth/oAuth/login/callback")
		}
		s.socialClient.SetGoogleCallbackURL(redirectURL)
		url = s.socialClient.GoogleConfig.Config.AuthCodeURL(state, []oauth2.AuthCodeOption{
			oauth2.AccessTypeOffline,
			oauth2.ApprovalForce,
		}...)
	} else {
		openlog.Error("Invalid Provider", openlog.WithTags(openlog.Tags{"provider": provider}))
		return customerr.ErrorHandler("122", nil, 0, language)
	}
	return customerr.ErrorHandler("123", url, 0, language)
}

// IdentitySignUpCallback handles the OAuth2 callback for sign-up flow.
// It verifies the token with the provider, creates a new user in the database,
// and returns user creation response or an error.
func (s *AuthService) IdentitySignUpCallback(ctx context.Context, provider, code, state, language string) constants.HTTPResponse {
	var respUser domain.UserCreateResponse
	if provider == constants.GoogleProvider {
		gProfile, err := s.socialClient.CheckGoogleToken(ctx, code)
		if err != nil {
			return customerr.ErrorHandler("124", nil, 0, language)
		}
		if err := s.rep.ExecInTx(func(tx *gorm.DB) error {
			// Check if user already exists
			_, err := s.rep.GetUserByEmail(constants.NoTx, gProfile.GetEmail())
			if err == nil {
				return customerr.New("128", "user already exists")
			}
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				openlog.Error("[IdentitySignUpCallback]", openlog.WithErr(err))
				return err
			}
			var userDomainModel domain.UserCreateRequest
			userDomainModel.Email = gProfile.GetEmail()
			userDomainModel.Username = gProfile.GetDisplayName()
			userDomainModel.FederatedUser = true
			userDBModel, err := s.rep.CreateUser(tx, userDomainModel)
			if err != nil {
				openlog.Error(err.Error())
				return customerr.Wrap("127", err)
			}
			openlog.Debug("[IdentitySignUpCallback]", openlog.WithTags(openlog.Tags{"userDBModel": userDBModel}))
			if err := utils.Copy(&respUser, &userDBModel, map[string]string{}); err != nil {
				openlog.Error("[IdentitySignUpCallback]", openlog.WithTags(openlog.Tags{"err": err}))
				return customerr.Wrap("127", err)
			}
			openlog.Debug("[IdentitySignUpCallback]", openlog.WithTags(openlog.Tags{"resp": respUser}))
			return nil
		}); err != nil {
			// Check for coded error
			if codedErr, ok := err.(*customerr.CodedError); ok {
				return customerr.ErrorHandler(codedErr.Code, nil, 0, language)
			}
			return customerr.CustomErrorHandler("105", nil, 0, language, func(s string) string { return err.Error() })
		}
	} else {
		openlog.Error("Invalid Provider", openlog.WithTags(openlog.Tags{"provider": provider}))
		return customerr.ErrorHandler("125", nil, 0, language)
	}
	return customerr.ErrorHandler("129", respUser, 0, language)
}

// IdentitySignInCallback handles OAuth2 callback for sign-in flow.
// It verifies token, checks user existence, updates login state, and returns tokens.
func (s *AuthService) IdentitySignInCallback(ctx context.Context, provider, code, state, language string) constants.HTTPResponse {
	var userObj domain.User
	var userModelObj = &model.User{}
	if provider == constants.GoogleProvider {
		gProfile, err := s.socialClient.CheckGoogleToken(ctx, code)
		if err != nil {
			return customerr.ErrorHandler("130", nil, 0, language)
		}
		userModelObj.Email = gProfile.GetEmail()
		userModelObj.FederatedUser = true
		if err := s.rep.ExecInTx(func(tx *gorm.DB) error {
			users, err := s.rep.GetUsers(constants.NoTx, *userModelObj)
			if err != nil {
				openlog.Error(err.Error())
				return err
			}
			if len(users) == 0 {
				return customerr.New("131", "User Not Found")
			}

			if len(users) != 1 {
				return customerr.New("139", "Found Duplicates")
			}

			userModelObj = &users[0]

			// //User already logged
			// if userModelObj.IsLogged {
			// 	return customerr.New("137", "User Already logged")
			// }

			userModelObj.IsLogged = true
			userModelObj, err = s.rep.UpdateUser(tx, userModelObj.ID, *userModelObj)
			if err != nil {
				return customerr.Wrap("132", err)
			}

			if err := utils.Copy(&userObj, &userModelObj, map[string]string{}); err != nil {
				openlog.Error(err.Error())
				return customerr.Wrap("133", err)
			}

			openlog.Debug("[IdentitySignInCallback]", openlog.WithTags(openlog.Tags{"UserObj": userObj}))

			//Generate tokens
			tokenObj, err := common.GenerateAllTokens(userObj)
			if err != nil {
				openlog.Error(err.Error())
				return customerr.Wrap("134", err)
			}

			if err := utils.Copy(&userObj, &tokenObj, map[string]string{}); err != nil {
				openlog.Error(err.Error())
				return customerr.Wrap("133", err)
			}
			return nil
		}); err != nil {
			// Check for coded error
			if codedErr, ok := err.(*customerr.CodedError); ok {
				return customerr.ErrorHandler(codedErr.Code, nil, 0, language)
			}
			return customerr.CustomErrorHandler("105", nil, 0, language, func(s string) string { return err.Error() })
		}
	} else {
		openlog.Error("Invalid Provider", openlog.WithTags(openlog.Tags{"provider": provider}))
		return customerr.ErrorHandler("135", nil, 0, language)
	}
	return customerr.ErrorHandler("136", userObj, 0, language)
}

// SignUp handles user registration with email/password and other info.
// It checks for existing users and creates a new user record in the DB.
func (s *AuthService) SignUp(userDomainModel domain.UserCreateRequest, language string) (resp constants.HTTPResponse) {
	var respUser domain.UserCreateResponse
	if err := s.rep.ExecInTx(func(tx *gorm.DB) error {
		// Check if user already exists
		_, err := s.rep.GetUserByEmail(constants.NoTx, userDomainModel.Email)
		if err == nil {
			return customerr.New("103", "user already exists")
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			openlog.Error("[SignUp]", openlog.WithErr(err))
			return err
		}
		userDBModel, err := s.rep.CreateUser(tx, userDomainModel)
		if err != nil {
			openlog.Error(err.Error())
			return customerr.Wrap("102", err)
		}
		openlog.Debug("[SignUp]", openlog.WithTags(openlog.Tags{"userDBModel": userDBModel}))
		if err := utils.Copy(&respUser, &userDBModel, map[string]string{}); err != nil {
			openlog.Error("[SignUp]", openlog.WithTags(openlog.Tags{"err": err}))
			return customerr.Wrap("102", err)
		}
		openlog.Debug("[SignUp]", openlog.WithTags(openlog.Tags{"resp": respUser}))
		return nil
	}); err != nil {
		// Check for coded error
		if codedErr, ok := err.(*customerr.CodedError); ok {
			return customerr.ErrorHandler(codedErr.Code, nil, 0, language)
		}
		return customerr.CustomErrorHandler("105", nil, 0, language, func(s string) string { return err.Error() })
	}
	return customerr.ErrorHandler("104", respUser, 1, language)
}

// Login authenticates a user with email and password.
// It verifies credentials, updates login state, and returns tokens.
func (s *AuthService) Login(reqObj domain.LoginRequest, language string) constants.HTTPResponse {
	var userObj domain.User
	//Get user by Email
	if err := s.rep.ExecInTx(func(tx *gorm.DB) error {
		var userModelObj = &model.User{}
		// Check if user already exists
		userModelObj.Email = reqObj.Email
		users, err := s.rep.GetUsers(constants.NoTx, *userModelObj)
		if err != nil {
			openlog.Error(err.Error())
			return err
		}
		if len(users) == 0 {
			return customerr.New("108", "User Not Found")
		}

		if len(users) != 1 {
			return customerr.New("139", "Found Duplicates")
		}

		userModelObj = &users[0]

		//check password
		if !common.VerifyPassword(reqObj.Password, userModelObj.Password) {
			return customerr.New("109", "Invalid Password")
		}

		// //User already logged
		// if userModelObj.IsLogged {
		// 	return customerr.New("138", "User Already logged")
		// }

		userModelObj.IsLogged = true
		userModelObj, err = s.rep.UpdateUser(tx, userModelObj.ID, *userModelObj)
		if err != nil {
			return customerr.Wrap("118", err)
		}

		if err := utils.Copy(&userObj, &userModelObj, map[string]string{}); err != nil {
			openlog.Error(err.Error())
			return customerr.Wrap("110", err)
		}

		openlog.Debug("[Login]", openlog.WithTags(openlog.Tags{"UserObj": userObj}))

		//Generate tokens
		tokenObj, err := common.GenerateAllTokens(userObj)
		if err != nil {
			openlog.Error(err.Error())
			return customerr.Wrap("111", err)
		}

		if err := utils.Copy(&userObj, &tokenObj, map[string]string{}); err != nil {
			openlog.Error(err.Error())
			return customerr.Wrap("110", err)
		}
		return nil
	}); err != nil {
		// Check for coded error
		if codedErr, ok := err.(*customerr.CodedError); ok {
			return customerr.ErrorHandler(codedErr.Code, nil, 0, language)
		}
		return customerr.CustomErrorHandler("105", nil, 0, language, func(s string) string { return err.Error() })
	}
	return customerr.ErrorHandler("112", userObj, 1, language)
}

// Logout logs out a user by setting their logged-in status to false.
// It verifies the user exists and is currently logged in before updating the state.
func (s *AuthService) Logout(userID, language string) constants.HTTPResponse {
	var tokenObj *domain.Token
	if err := s.rep.ExecInTx(func(tx *gorm.DB) (err error) {
		// Check if user already exists
		var userModelObj *model.User
		userModelObj, err = s.rep.GetUserByID(constants.NoTx, userID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				openlog.Error(err.Error())
				return customerr.New("119", "User Not Found")
			}
			return err
		}

		if !userModelObj.IsLogged {
			return customerr.New("120", "User not logged in")
		}

		userModelObj.IsLogged = false
		_, err = s.rep.UpdateUser(tx, userID, *userModelObj)
		if err != nil {
			return customerr.Wrap("121", err)
		}

		return nil
	}); err != nil {
		// Check for coded error
		if codedErr, ok := err.(*customerr.CodedError); ok {
			return customerr.ErrorHandler(codedErr.Code, nil, 0, language)
		}
		return customerr.CustomErrorHandler("105", nil, 0, language, func(s string) string { return err.Error() })
	}
	return customerr.ErrorHandler("117", tokenObj, 1, language)
}

// RefreshToken generates new authentication tokens for a given user.
// It validates that the user exists and then creates new tokens.
func (s *AuthService) RefreshToken(userID, language string) constants.HTTPResponse {
	var tokenObj *domain.Token
	if err := s.rep.ExecInTx(func(tx *gorm.DB) (err error) {
		// Check if user already exists
		var userModelObj *model.User
		userModelObj, err = s.rep.GetUserByID(constants.NoTx, userID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				openlog.Error(err.Error())
				return customerr.New("113", "User Not Found")
			}
			return err
		}
		var userObj domain.User
		if err := utils.Copy(&userObj, &userModelObj, map[string]string{}); err != nil {
			openlog.Error(err.Error())
			return customerr.Wrap("114", err)
		}

		//Generate tokens
		tokenObj, err = common.GenerateAllTokens(userObj)
		if err != nil {
			openlog.Error(err.Error())
			return customerr.Wrap("115", err)
		}
		tokenObj.SetUserID(userObj.ID)
		return nil
	}); err != nil {
		// Check for coded error
		if codedErr, ok := err.(*customerr.CodedError); ok {
			return customerr.ErrorHandler(codedErr.Code, nil, 0, language)
		}
		return customerr.CustomErrorHandler("105", nil, 0, language, func(s string) string { return err.Error() })
	}
	return customerr.ErrorHandler("117", tokenObj, 1, language)
}
