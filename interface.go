package main

import (
	"context"

	"golang.org/x/oauth2"
)

type GDriveAPI interface {
	List(f string) (*ResourceList, error)
	Upload(body []byte, id, mimeType string) (*Resource, error)
	Download(id string) ([]byte, error)
	Delete(id string) (any, error)
	Get(id string) (*Resource, error)
	Rename(id string, name string) (*Resource, error)

	RequestAuthorization() (*AuthorizationResponse, error)
	PoolTokenWithContext(ctx context.Context, code string) (*oauth2.Token, error)
	RefreshToken(token *oauth2.Token) (*oauth2.Token, error)
	RevokeToken(token *oauth2.Token) error
}
