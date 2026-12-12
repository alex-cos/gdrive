package main

import (
	"context"
	"io"

	"golang.org/x/oauth2"
)

type GDriveAPI interface {
	List(f string) (*ResourceList, error)
	Upload(content io.Reader, size int64, id, mimeType string) (*Resource, error)
	Download(id string, w io.Writer) error
	Delete(id string) (any, error)
	Get(id string) (*Resource, error)
	Rename(id string, name string) (*Resource, error)

	RequestAuthorization() (*AuthorizationResponse, error)
	PoolTokenWithContext(ctx context.Context, code string) (*oauth2.Token, error)
	RefreshToken(token *oauth2.Token) (*oauth2.Token, error)
	RevokeToken(token *oauth2.Token) error
}
