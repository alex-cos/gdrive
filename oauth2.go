package main

import (
	"context"
	"errors"
	"net/url"
	"time"

	"golang.org/x/oauth2"
)

// Endpoint is Google's Drive OAuth 2.0 endpoint.
var Endpoint = oauth2.Endpoint{ //nolint: gosec // G101: public URLs, not credentials.
	AuthURL:   "https://oauth2.googleapis.com/device/code",
	TokenURL:  "https://oauth2.googleapis.com/token",
	AuthStyle: oauth2.AuthStyleInParams,
}

type AuthorizationResponse struct {
	DeviceCode      string `json:"device_code"`
	UserCode        string `json:"user_code"`
	VerificationURL string `json:"verification_url"`
	ExpiresIn       int    `json:"expires_in"`
	Interval        int    `json:"interval"`
}

type PoolingResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
}

type RefreshResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}

func (thiz *GDriveAPIImpl) RequestAuthorization() (*AuthorizationResponse, error) {
	values := url.Values{
		"client_id":     {thiz.config.ClientID},
		"response_type": {"code"},
		"access_type":   {"offline"},
		"scope":         {"https://www.googleapis.com/auth/drive.file"},
	}
	headers := map[string]string{
		"Content-Type": "application/x-www-form-urlencoded",
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	jsonResp, err := thiz.queryWithBody(ctx, "POST", Endpoint.AuthURL,
		nil, headers, []byte(values.Encode()), &AuthorizationResponse{},
	)
	if err != nil {
		return nil, err
	}

	return jsonResp.(*AuthorizationResponse), err //nolint: errcheck
}

func (thiz *GDriveAPIImpl) PoolTokenWithContext(ctx context.Context, code string) (*oauth2.Token, error) {
	var tok *oauth2.Token

	values := url.Values{
		"client_id":     {thiz.config.ClientID},
		"client_secret": {thiz.config.ClientSecret},
		"device_code":   {code},
		"grant_type":    {"urn:ietf:params:oauth:grant-type:device_code"},
	}
	headers := map[string]string{
		"Content-Type": "application/x-www-form-urlencoded",
	}
	jsonResp, err := thiz.queryWithBody(
		ctx, "POST", thiz.config.Endpoint.TokenURL,
		nil, headers, []byte(values.Encode()), &PoolingResponse{},
	)
	if err != nil {
		return nil, err
	}
	pooling, ok := jsonResp.(*PoolingResponse)
	if ok {
		tok = &oauth2.Token{
			AccessToken:  pooling.AccessToken,
			TokenType:    pooling.TokenType,
			RefreshToken: pooling.RefreshToken,
			Expiry:       time.Now().Add(time.Duration(pooling.ExpiresIn) * time.Second),
		}
	} else {
		return nil, errors.New("the response is malformed")
	}

	return tok, nil
}

func (thiz *GDriveAPIImpl) RefreshToken(token *oauth2.Token) (*oauth2.Token, error) {
	var tok *oauth2.Token

	values := url.Values{
		"client_id":     {thiz.config.ClientID},
		"client_secret": {thiz.config.ClientSecret},
		"refresh_token": {token.RefreshToken},
		"grant_type":    {"refresh_token"},
	}
	headers := map[string]string{
		"Content-Type": "application/x-www-form-urlencoded",
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	jsonResp, err := thiz.queryWithBody(
		ctx, "POST", thiz.config.Endpoint.TokenURL,
		nil, headers, []byte(values.Encode()), &RefreshResponse{},
	)
	if err != nil {
		return nil, err
	}

	pooling, ok := jsonResp.(*RefreshResponse)
	if ok {
		tok = &oauth2.Token{
			AccessToken:  pooling.AccessToken,
			TokenType:    pooling.TokenType,
			RefreshToken: token.RefreshToken,
			Expiry:       time.Now().Add(time.Duration(pooling.ExpiresIn) * time.Second),
		}
	} else {
		return nil, errors.New("the response is malformed")
	}

	return tok, nil
}

func (thiz *GDriveAPIImpl) RevokeToken(token *oauth2.Token) error {
	headers := map[string]string{
		"Content-Type": "application/x-www-form-urlencoded",
	}
	// The access token expires within an hour, whereas revoking the refresh token
	// always works and invalidates both.
	revoked := token.RefreshToken
	if revoked == "" {
		revoked = token.AccessToken
	}
	values := url.Values{
		"token": {revoked},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, err := thiz.queryWithBody(ctx, "POST", "https://oauth2.googleapis.com/revoke",
		nil, headers, []byte(values.Encode()), nil,
	)

	return err
}
