package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/alexeyco/simpletable"
	"github.com/jftuga/ellipsis"
	"golang.org/x/oauth2"
)

const tokenFile = "token.json"

func getHTTPClient() *http.Client {
	return &http.Client{
		Timeout:       15 * time.Second,
		Transport:     nil,
		CheckRedirect: nil,
		Jar:           nil,
	}
}

func loadToken() (*oauth2.Token, error) {
	filename, _ := filepath.Abs(filepath.Join(currentdir, "..", "temp", tokenFile))
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("unable to load oauth token: %w", err)
	}
	defer file.Close()
	tok := &oauth2.Token{}
	err = json.NewDecoder(file).Decode(tok)
	return tok, err
}

func saveToken(token *oauth2.Token) error {
	filename, _ := filepath.Abs(filepath.Join(currentdir, "..", "temp", tokenFile))
	file, err := os.OpenFile(filename, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return fmt.Errorf("unable to cache oauth token: %w", err)
	}
	defer file.Close()
	return json.NewEncoder(file).Encode(token)
}

func authProcess(conf *oauth2.Config) error {
	var token *oauth2.Token

	api := New(conf)
	auth, err := api.RequestAuthorization()
	if err != nil {
		return err
	}
	expiresIn := auth.ExpiresIn
	if expiresIn == 0 {
		expiresIn = 300
	}

	fmt.Fprintln(os.Stdout, "Please confirm and verify authorization by entering the following code at the following URL:")
	fmt.Fprintf(os.Stdout, "URL  = %s\n", auth.VerificationURL)
	fmt.Fprintf(os.Stdout, "Code = %s\n", auth.UserCode)
	fmt.Fprintf(os.Stdout, "Expires In = %d seconds\n", expiresIn)
	fmt.Fprintf(os.Stdout, "The processus is waiting for this validation ")

	// Create context with timeout based on expiration time from auth response

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(expiresIn)*time.Second)
	defer cancel()
	for {
		// Use a shorter context for individual polling requests to avoid blocking too long on failed requests
		poolCtx, poolCancel := context.WithTimeout(ctx, 10*time.Second)
		token, err = api.PoolTokenWithContext(poolCtx, auth.DeviceCode)
		poolCancel()
		if err == nil {
			break
		}
		// Check if it's a context deadline exceeded error (timeout)
		if ctx.Err() == context.DeadlineExceeded {
			return errors.New("authorization timeout: device code expired")
		}
		fmt.Fprintf(os.Stdout, ".")
		time.Sleep(time.Second * 10)
	}
	fmt.Fprintf(os.Stdout, "Authorization was successful, saving received token.\n")

	return saveToken(token)
}

func refreshToken(conf *oauth2.Config, tok *oauth2.Token) (*oauth2.Token, error) {
	ctx := context.WithValue(context.Background(), oauth2.HTTPClient, getHTTPClient())
	client := conf.Client(ctx, tok)
	api := NewWithClient(conf, client)
	token, err := api.RefreshToken(tok)
	if err != nil {
		return nil, err
	}
	fmt.Fprintf(os.Stdout, "Token has been successfully refreshed, saving new token\n")

	return token, saveToken(token)
}

func revokeToken(conf *oauth2.Config, tok *oauth2.Token) error {
	ctx := context.WithValue(context.Background(), oauth2.HTTPClient, getHTTPClient())
	client := conf.Client(ctx, tok)
	api := NewWithClient(conf, client)
	err := api.RevokeToken(tok)
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stdout, "Token has been successfully revoked\n")

	return nil
}

func verifyToken(token *oauth2.Token) bool {
	return token.Valid()
}

func listFiles(conf *oauth2.Config, filter string) error {
	tok, err := loadToken()
	if err != nil {
		return err
	}
	if !verifyToken(tok) {
		tok, err = refreshToken(conf, tok)
		if err != nil {
			return err
		}
	}
	ctx := context.WithValue(context.Background(), oauth2.HTTPClient, getHTTPClient())
	client := conf.Client(ctx, tok)
	api := NewWithClient(conf, client)

	table := simpletable.New()
	table.SetStyle(simpletable.StyleCompactLite)
	table.Header = &simpletable.Header{
		Cells: []*simpletable.Cell{
			{Align: simpletable.AlignCenter, Text: "ID"},
			{Align: simpletable.AlignCenter, Text: "SIZE"},
			{Align: simpletable.AlignCenter, Text: "CREATED"},
			{Align: simpletable.AlignCenter, Text: "MINE"},
			{Align: simpletable.AlignCenter, Text: "FILENAME"},
		},
	}
	f := ""
	if filter != "" {
		f = fmt.Sprintf("name contains '%s'", filter)
	}
	resp, err := api.List(f)
	if err != nil {
		return err
	}
	for i := range resp.Files {
		file := resp.Files[i]
		line := []*simpletable.Cell{
			{Align: simpletable.AlignLeft, Text: ellipsis.Shorten(file.ID, 34)},
			{Align: simpletable.AlignRight, Text: ellipsis.Shorten(file.Size, 15)},
			{Align: simpletable.AlignRight, Text: ellipsis.Shorten(file.CreatedTime, 24)},
			{Align: simpletable.AlignRight, Text: strconv.FormatBool(file.OwnedByMe)},
			{Align: simpletable.AlignRight, Text: ellipsis.Shorten(file.Name, 32)},
		}
		table.Body.Cells = append(table.Body.Cells, line)
	}
	fmt.Fprintln(os.Stdout, table.String())

	return nil
}

func infoFile(conf *oauth2.Config, id string) error {
	tok, err := loadToken()
	if err != nil {
		return err
	}
	if !verifyToken(tok) {
		tok, err = refreshToken(conf, tok)
		if err != nil {
			return err
		}
	}
	ctx := context.WithValue(context.Background(), oauth2.HTTPClient, getHTTPClient())
	client := conf.Client(ctx, tok)
	api := NewWithClient(conf, client)

	resp, err := api.Get(id)
	if err != nil {
		return err
	}
	table := simpletable.New()
	table.SetStyle(simpletable.StyleCompactLite)
	table.Body.Cells = [][]*simpletable.Cell{
		{
			{Align: simpletable.AlignLeft, Text: "ID"},
			{Align: simpletable.AlignLeft, Text: ellipsis.Shorten(resp.ID, 34)},
		},
		{
			{Align: simpletable.AlignLeft, Text: "Name"},
			{Align: simpletable.AlignLeft, Text: resp.Name},
		},
		{
			{Align: simpletable.AlignLeft, Text: "MimeType"},
			{Align: simpletable.AlignLeft, Text: resp.MimeType},
		},
		{
			{Align: simpletable.AlignLeft, Text: "Description"},
			{Align: simpletable.AlignLeft, Text: resp.Description},
		},
		{
			{Align: simpletable.AlignLeft, Text: "Trashed"},
			{Align: simpletable.AlignLeft, Text: strconv.FormatBool(resp.Trashed)},
		},
		{
			{Align: simpletable.AlignLeft, Text: "Version"},
			{Align: simpletable.AlignLeft, Text: resp.Version},
		},
		{
			{Align: simpletable.AlignLeft, Text: "Created"},
			{Align: simpletable.AlignLeft, Text: resp.CreatedTime},
		},
		{
			{Align: simpletable.AlignLeft, Text: "Modified"},
			{Align: simpletable.AlignLeft, Text: resp.ModifiedTime},
		},
		{
			{Align: simpletable.AlignLeft, Text: "Shared"},
			{Align: simpletable.AlignLeft, Text: strconv.FormatBool(resp.Shared)},
		},
		{
			{Align: simpletable.AlignLeft, Text: "OwnedByMe"},
			{Align: simpletable.AlignLeft, Text: strconv.FormatBool(resp.OwnedByMe)},
		},
		{
			{Align: simpletable.AlignLeft, Text: "Extension"},
			{Align: simpletable.AlignLeft, Text: resp.FileExtension},
		},
		{
			{Align: simpletable.AlignLeft, Text: "MD5"},
			{Align: simpletable.AlignLeft, Text: resp.MD5Checksum},
		},
		{
			{Align: simpletable.AlignLeft, Text: "Size"},
			{Align: simpletable.AlignLeft, Text: resp.Size},
		},
		{
			{Align: simpletable.AlignLeft, Text: "Bytes Used"},
			{Align: simpletable.AlignLeft, Text: resp.QuotaBytesUsed},
		},
		{
			{Align: simpletable.AlignLeft, Text: "Authorized"},
			{Align: simpletable.AlignLeft, Text: strconv.FormatBool(resp.IsAppAuthorized)},
		},
	}
	fmt.Fprintln(os.Stdout, table.String())

	return nil
}

func renameFile(conf *oauth2.Config, id, name string) error {
	tok, err := loadToken()
	if err != nil {
		return err
	}
	if !verifyToken(tok) {
		tok, err = refreshToken(conf, tok)
		if err != nil {
			return err
		}
	}
	ctx := context.WithValue(context.Background(), oauth2.HTTPClient, getHTTPClient())
	client := conf.Client(ctx, tok)
	api := NewWithClient(conf, client)

	_, err = api.Rename(id, name)
	return err
}

func putFile(conf *oauth2.Config, filename, id string) error {
	if _, err := os.Stat(filename); err != nil {
		return err
	}
	ext := filepath.Ext(filename)
	mimeType := mime.TypeByExtension(ext)
	data, err := os.ReadFile(filename)
	if err != nil {
		return err
	}
	tok, err := loadToken()
	if err != nil {
		return err
	}
	if !verifyToken(tok) {
		tok, err = refreshToken(conf, tok)
		if err != nil {
			return err
		}
	}
	ctx := context.WithValue(context.Background(), oauth2.HTTPClient, getHTTPClient())
	client := conf.Client(ctx, tok)
	api := NewWithClient(conf, client)

	resp, err := api.Upload(data, id, mimeType)
	if err != nil {
		return err
	}
	file := filepath.Base(filename)
	if len(file) > 0 {
		_, err = api.Rename(resp.ID, file)
	}
	return err
}

func getFile(conf *oauth2.Config, id, filename string) error {
	tok, err := loadToken()
	if err != nil {
		return err
	}
	if !verifyToken(tok) {
		tok, err = refreshToken(conf, tok)
		if err != nil {
			return err
		}
	}
	ctx := context.WithValue(context.Background(), oauth2.HTTPClient, getHTTPClient())
	client := conf.Client(ctx, tok)
	api := NewWithClient(conf, client)

	resp, err := api.Download(id)
	if err != nil {
		return err
	}

	return os.WriteFile(filename, resp, 0644)
}

func deleteFile(conf *oauth2.Config, id string) error {
	tok, err := loadToken()
	if err != nil {
		return err
	}
	if !verifyToken(tok) {
		tok, err = refreshToken(conf, tok)
		if err != nil {
			return err
		}
	}
	ctx := context.WithValue(context.Background(), oauth2.HTTPClient, getHTTPClient())
	client := conf.Client(ctx, tok)
	api := NewWithClient(conf, client)

	_, err = api.Delete(id)
	if err != nil {
		return err
	}

	return nil
}
