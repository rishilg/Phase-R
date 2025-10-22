package social

import (
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"

	"github.com/go-chassis/go-archaius"
	"github.com/go-chassis/openlog"
	jwt "github.com/golang-jwt/jwt/v4"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

// Client handles communication with various social OAuth2 providers (currently Google).
// It manages token exchanges, public key caching for token verification, and profile extraction.
type Client struct {
	client *http.Client

	// Synchronizes access to Google public keys for JWT verification.
	googleMutex          sync.RWMutex
	googleCerts          []*rsa.PublicKey // Cached Google public keys used to verify JWT tokens.
	googleCertsRefreshAt int64            // Unix timestamp to trigger certificate refresh.

	GoogleConfig *oAuthConfig // OAuth2 configuration for Google provider.
}

// oAuthConfig wraps oauth2.Config to add potential custom behaviors per provider.
type oAuthConfig struct {
	Config *oauth2.Config
}

// SetGoogleCallbackURL updates the redirect URL used in Google's OAuth2 flow.
func (c *Client) SetGoogleCallbackURL(url string) {
	c.GoogleConfig.Config.RedirectURL = url
}

// JwksCerts represents a collection of JSON Web Key Set (JWKS) certificates used for token verification.
type JwksCerts struct {
	Keys []*JwksCert `json:"keys"`
}

// JwksCert holds individual JSON Web Key parameters for verifying Apple Sign In or similar tokens.
type JwksCert struct {
	Kty string `json:"kty"` // Key type, e.g. "RSA".
	Kid string `json:"kid"` // Key ID.
	Use string `json:"use"` // Intended use, e.g. "sig" for signature.
	Alg string `json:"alg"` // Algorithm used.
	N   string `json:"n"`   // Modulus.
	E   string `json:"e"`   // Exponent.
}

// GoogleProfile defines the minimal interface to abstract user profile info retrieved from Google.
type GoogleProfile interface {
	GetDisplayName() string
	GetEmail() string
	GetAvatarImageURL() string
	GetGoogleID() string
	GetOriginalGoogleID() string
}

// JWTGoogleProfile contains profile fields extracted from a validated Google ID token (JWT).
// Includes standard JWT claims and Google-specific profile information.
type JWTGoogleProfile struct {
	Iss           string `json:"iss"`            // Token issuer
	Sub           string `json:"sub"`            // Subject (Google user ID)
	Azp           string `json:"azp"`            // Authorized party
	Aud           string `json:"aud"`            // Audience
	Iat           int64  `json:"iat"`            // Issued At (timestamp)
	Exp           int64  `json:"exp"`            // Expiration time (timestamp)
	Email         string `json:"email"`          // User email
	EmailVerified bool   `json:"email_verified"` // Email verification status
	Name          string `json:"name"`           // Full name
	Picture       string `json:"picture"`        // Profile picture URL
	GivenName     string `json:"given_name"`     // Given name
	FamilyName    string `json:"family_name"`    // Family name
	Locale        string `json:"locale"`         // User locale
}

// GetDisplayName returns the user's full name.
func (p *JWTGoogleProfile) GetDisplayName() string {
	return p.Name
}

// GetEmail returns the user's email address.
func (p *JWTGoogleProfile) GetEmail() string {
	return p.Email
}

// GetAvatarImageURL returns the URL of the user's profile picture.
func (p *JWTGoogleProfile) GetAvatarImageURL() string {
	return p.Picture
}

// GetGoogleID returns the user's Google unique ID.
func (p *JWTGoogleProfile) GetGoogleID() string {
	return p.Sub
}

// GetOriginalGoogleID returns the original Google ID. Here, it is a dummy implementation.
func (p *JWTGoogleProfile) GetOriginalGoogleID() string {
	return ""
}

// GooglePlayServiceProfile represents a Google Play Games profile obtained via access token.
type GooglePlayServiceProfile struct {
	PlayerID         string `json:"playerId"`         // Unique player ID
	DisplayName      string `json:"displayName"`      // Player's display name
	AvatarImageURL   string `json:"avatarImageUrl"`   // Player's avatar URL
	OriginalPlayerID string `json:"originalPlayerId"` // Original player ID if any
}

// GetDisplayName returns the player's display name.
func (p *GooglePlayServiceProfile) GetDisplayName() string {
	return p.DisplayName
}

// GetEmail returns an empty string because Google Play Games API does not expose email.
func (p *GooglePlayServiceProfile) GetEmail() string {
	return ""
}

// GetAvatarImageURL returns the player's avatar image URL.
func (p *GooglePlayServiceProfile) GetAvatarImageURL() string {
	return p.AvatarImageURL
}

// GetGoogleID returns the player ID.
func (p *GooglePlayServiceProfile) GetGoogleID() string {
	return p.PlayerID
}

// GetOriginalGoogleID returns the original player ID.
func (p *GooglePlayServiceProfile) GetOriginalGoogleID() string {
	return p.OriginalPlayerID
}

// NewClient initializes and returns a new social Client configured for Google OAuth2 with a specified HTTP timeout.
// It reads Google credentials from configuration and prepares OAuth2 client.
func NewClient(timeout time.Duration) (*Client, error) {
	// Load Google OAuth2 credentials JSON from configuration and create OAuth2 config.
	gCnf, err := google.ConfigFromJSON([]byte(archaius.GetString("oauth2.google_credentials_json", "")),
		"email", "profile", "openid",
		"https://www.googleapis.com/auth/games",
		"https://www.googleapis.com/auth/drive.appdata",
	)
	if err != nil {
		openlog.Error("Failed to parse Google's credentials JSON: " + err.Error())
		return nil, err
	}

	gCnf.Endpoint = google.Endpoint

	return &Client{
		client: &http.Client{
			Timeout: timeout,
		},

		GoogleConfig: &oAuthConfig{
			Config: gCnf,
		},
	}, nil
}

// exchangeGoogleAuthCode exchanges a Google OAuth2 authorization code for an access token.
func (c *Client) exchangeGoogleAuthCode(ctx context.Context, authCode string) (*oauth2.Token, error) {
	if c.GoogleConfig == nil {
		return nil, fmt.Errorf("failed to exchange authorization code due to misconfiguration")
	}

	token, err := c.GoogleConfig.Config.Exchange(ctx, authCode)
	if err != nil {
		openlog.Error("Failed to exchange authorization code for a token.", openlog.WithErr(err))
		return nil, fmt.Errorf("failed to exchange authorization code for a token: %v", err)
	}

	return token, nil
}

// CheckGoogleToken validates the given Google ID token, verifies its signature and claims,
// refreshes Google public keys as needed, and returns the user's GoogleProfile on success.
// Supports fallback to exchanging authorization codes and retrieving profile info from Google Play Services.
func (c *Client) CheckGoogleToken(ctx context.Context, idToken string) (GoogleProfile, error) {
	openlog.Debug(fmt.Sprintf("Checking Google ID : idToken %s", idToken))

	c.googleMutex.RLock()
	if c.googleCertsRefreshAt < time.Now().UTC().Unix() {
		// Release the read lock and perform a certificate refresh.
		c.googleMutex.RUnlock()
		c.googleMutex.Lock()
		if c.googleCertsRefreshAt < time.Now().UTC().Unix() {
			certs := make(map[string]string, 3)
			err := c.request(ctx, "google cert", "https://www.googleapis.com/oauth2/v1/certs", nil, &certs)
			if err != nil {
				c.googleMutex.Unlock()
				return nil, err
			}
			newCerts := make([]*rsa.PublicKey, 0, len(certs))
			var newRefreshAt int64
			for _, data := range certs {
				currentBlock, _ := pem.Decode([]byte(data))
				if currentBlock == nil {
					// Block was invalid, ignore it and try the next.
					continue
				}
				currentCert, err := x509.ParseCertificate(currentBlock.Bytes)
				if err != nil {
					// Certificate was invalid, ignore it and try the next.
					continue
				}
				t := time.Now()
				if currentCert.NotBefore.After(t) || currentCert.NotAfter.Before(t) {
					// Certificate not yet valid or has already expired, skip it.
					continue
				}
				pub, ok := currentCert.PublicKey.(*rsa.PublicKey)
				if !ok {
					// Certificate was not an RSA public key.
					continue
				}
				newCerts = append(newCerts, pub)
				if newRefreshAt == 0 || newRefreshAt > currentCert.NotAfter.UTC().Unix() {
					// Refresh all certs 1 hour before the soonest expiry is due.
					newRefreshAt = currentCert.NotAfter.UTC().Unix() - 3600
				}
			}
			if len(newCerts) == 0 {
				c.googleMutex.Unlock()
				return nil, errors.New("error finding valid google cert")
			}
			c.googleCerts = newCerts
			c.googleCertsRefreshAt = newRefreshAt
		}
		c.googleMutex.Unlock()
		c.googleMutex.RLock()
	}
	googleCerts := c.googleCerts
	c.googleMutex.RUnlock()

	var err error
	var token *jwt.Token
	for _, cert := range googleCerts {
		// Try to parse and verify the token with each of the currently available certificates.
		token, err = jwt.Parse(idToken, func(token *jwt.Token) (any, error) {
			if s, ok := token.Method.(*jwt.SigningMethodRSA); !ok || s.Hash != crypto.SHA256 {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}

			claims := token.Claims.(jwt.MapClaims)
			if !claims.VerifyIssuer("accounts.google.com", true) && !claims.VerifyIssuer("https://accounts.google.com", true) {
				return nil, fmt.Errorf("unexpected issuer: %v", claims["iss"])
			}

			return cert, nil
		})
		if err == nil {
			// If any certificate worked, the token is valid.
			break
		}
	}

	// All verification attempts failed.
	if token == nil {
		// The id provided could be from the new auth flow. Let's exchange it for a token.
		t, err := c.exchangeGoogleAuthCode(ctx, idToken)
		if err != nil {
			openlog.Error(fmt.Sprintf("Failed to exchange an authorization code for an access token. auth_token : %s", idToken), openlog.WithErr(err))
			return nil, errors.New("google id token invalid")
		}

		openlog.Debug("Exchanged an authorization code for an access token.", openlog.WithTags(openlog.Tags{"token": t}))

		profile := GooglePlayServiceProfile{}
		if err := c.request(ctx, "google play services", "https://www.googleapis.com/games/v1/players/me?access_token="+url.QueryEscape(t.AccessToken), nil, &profile); err != nil {
			openlog.Error("Failed to request player info.", openlog.WithErr(err))
			for _, cert := range googleCerts {
				// Try to parse and verify the token with each of the currently available certificates.
				token, err = jwt.Parse(t.Extra("id_token").(string), func(token *jwt.Token) (interface{}, error) {
					if s, ok := token.Method.(*jwt.SigningMethodRSA); !ok || s.Hash != crypto.SHA256 {
						return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
					}

					claims := token.Claims.(jwt.MapClaims)
					if !claims.VerifyIssuer("accounts.google.com", true) && !claims.VerifyIssuer("https://accounts.google.com", true) {
						return nil, fmt.Errorf("unexpected issuer: %v", claims["iss"])
					}

					return cert, nil
				})
				if err == nil {
					// If any certificate worked, the token is valid.
					break
				}
			}
			if token == nil {
				return nil, errors.New("failed to request player info")
			}
		} else {
			if profile.PlayerID == "" {
				openlog.Error("Failed to parse playerId.", openlog.WithTags(openlog.Tags{
					"token": t,
				}))
				return nil, errors.New("player_id cannot be an empty string")
			}
			openlog.Debug("Obtained the player profile using an access token.", openlog.WithTags(openlog.Tags{
				"token":  t,
				"player": profile,
			}))
			return &profile, nil
		}

	}

	claims := token.Claims.(jwt.MapClaims)
	profile := &JWTGoogleProfile{}
	if v, ok := claims["iss"]; ok {
		if profile.Iss, ok = v.(string); !ok {
			return nil, errors.New("google id token iss field invalid")
		}
	} else {
		return nil, errors.New("google id token iss field missing")
	}
	if v, ok := claims["sub"]; ok {
		if profile.Sub, ok = v.(string); !ok {
			return nil, errors.New("google id token sub field invalid")
		}
	} else {
		return nil, errors.New("google id token sub field missing")
	}
	if v, ok := claims["azp"]; ok {
		if profile.Azp, ok = v.(string); !ok {
			return nil, errors.New("google id token azp field invalid")
		}
	} else {
		return nil, errors.New("google id token azp field missing")
	}
	if v, ok := claims["aud"]; ok {
		if profile.Aud, ok = v.(string); !ok {
			return nil, errors.New("google id token aud field invalid")
		}
	} else {
		return nil, errors.New("google id token aud field missing")
	}
	if v, ok := claims["iat"]; ok {
		switch val := v.(type) {
		case string:
			vi, err := strconv.Atoi(val)
			if err != nil {
				return nil, errors.New("google id token iat field invalid")
			}
			profile.Iat = int64(vi)
		case float64:
			profile.Iat = int64(val)
		case int64:
			profile.Iat = val
		default:
			return nil, errors.New("google id token iat field unknown")
		}
	}
	if v, ok := claims["exp"]; ok {
		switch val := v.(type) {
		case string:
			vi, err := strconv.Atoi(val)
			if err != nil {
				return nil, errors.New("google id token exp field invalid")
			}
			profile.Exp = int64(vi)
		case float64:
			profile.Exp = int64(val)
		case int64:
			profile.Exp = val
		default:
			return nil, errors.New("google id token exp field unknown")
		}
	}
	if v, ok := claims["email"]; ok {
		if profile.Email, ok = v.(string); !ok {
			return nil, errors.New("google id token email field invalid")
		}
	}
	if v, ok := claims["email_verified"]; ok {
		switch val := v.(type) {
		case bool:
			profile.EmailVerified = val
		case string:
			vb, err := strconv.ParseBool(val)
			if err != nil {
				return nil, errors.New("google id token email_verified field invalid")
			}
			profile.EmailVerified = vb
		default:
			return nil, errors.New("google id token email_verified field unknown")
		}
	}
	if v, ok := claims["name"]; ok {
		if profile.Name, ok = v.(string); !ok {
			return nil, errors.New("google id token name field invalid")
		}
	}
	if v, ok := claims["picture"]; ok {
		if profile.Picture, ok = v.(string); !ok {
			return nil, errors.New("google id token picture field invalid")
		}
	}
	if v, ok := claims["given_name"]; ok {
		if profile.GivenName, ok = v.(string); !ok {
			return nil, errors.New("google id token given name field invalid")
		}
	}
	if v, ok := claims["family_name"]; ok {
		if profile.FamilyName, ok = v.(string); !ok {
			return nil, errors.New("google id token family name field invalid")
		}
	}
	if v, ok := claims["locale"]; ok {
		if profile.Locale, ok = v.(string); !ok {
			return nil, errors.New("google id token locale field invalid")
		}
	}

	// Check token has not expired.
	if profile.Exp != 0 && profile.Exp < time.Now().UTC().Unix() {
		return nil, errors.New("google id token expired")
	}

	return profile, nil
}

// request makes an HTTP GET request to the specified path for a given provider,
// unmarshals the JSON response into the 'to' interface{} parameter.
func (c *Client) request(ctx context.Context, provider, path string, headers map[string]string, to interface{}) error {
	body, err := c.requestRaw(ctx, provider, path, headers)
	if err != nil {
		return err
	}
	err = json.Unmarshal(body, to)
	if err != nil {
		openlog.Warn("error decoding social response", openlog.WithTags(openlog.Tags{"provider": provider}), openlog.WithErr(err))
		return err
	}
	return nil
}

// requestRaw performs an HTTP GET request and returns the raw response body bytes.
// It handles errors for request creation, execution, and response reading.
// It also logs warnings/errors for non-200 status codes.
func (c *Client) requestRaw(ctx context.Context, provider, path string, headers map[string]string) ([]byte, error) {
	req, err := http.NewRequest("GET", path, nil)
	if err != nil {
		openlog.Warn("error constructing social request", openlog.WithTags(openlog.Tags{"provider": provider}), openlog.WithErr(err))
		return nil, err
	}
	req = req.WithContext(ctx)
	for k, v := range headers {
		req.Header.Add(k, v)
	}
	resp, err := c.client.Do(req)
	if err != nil {
		openlog.Warn("error executing social request", openlog.WithTags(openlog.Tags{"provider": provider}), openlog.WithErr(err))
		return nil, err
	}
	body, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil {
		openlog.Warn("error reading social response", openlog.WithTags(openlog.Tags{"provider": provider}), openlog.WithErr(err))
		return nil, err
	}
	switch resp.StatusCode {
	case 200:
		return body, nil
	case 401:
		return nil, fmt.Errorf("%v error url %v, status code %v, body %s", provider, path, resp.StatusCode, body)
	default:
		openlog.Warn("error response code from social request", openlog.WithTags(openlog.Tags{
			"provider": provider,
			"code":     resp.StatusCode,
			"body":     string(body),
		}))
		return nil, fmt.Errorf("%v error url %v, status code %v, body %s", provider, path, resp.StatusCode, body)
	}
}
