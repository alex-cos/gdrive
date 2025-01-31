package main

import (
	"errors"
	"net/url"
	"time"

	"golang.org/x/oauth2"
)

// Endpoint is Google's Drive OAuth 2.0 endpoint.
var Endpoint = oauth2.Endpoint{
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
	url1 := thiz.config.AuthCodeURL("", oauth2.AccessTypeOffline)

	headers := map[string]string{
		"Content-Type": "application/x-www-form-urlencoded",
	}

	jsonResp, err := thiz.doRequest("POST", url1, nil, headers, nil, &AuthorizationResponse{})
	if err != nil {
		return nil, err
	}
	return jsonResp.(*AuthorizationResponse), err //nolint: forcetypeassert
}

func (thiz *GDriveAPIImpl) PoolToken(code string) (*oauth2.Token, error) {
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

	jsonResp, err := thiz.doRequest("POST", thiz.config.Endpoint.TokenURL, values, headers, nil, &PoolingResponse{})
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
	jsonResp, err := thiz.doRequest("POST", thiz.config.Endpoint.TokenURL, values, headers, nil, &RefreshResponse{})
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
	values := url.Values{
		"token": {token.AccessToken},
	}
	_, err := thiz.doRequest("POST", "https://oauth2.googleapis.com/revoke", values, headers, nil, nil)
	return err
}
