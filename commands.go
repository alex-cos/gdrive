package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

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
	fmt.Printf("Please confirm and verify authorization by entering the following code at the following URL:\n")
	fmt.Printf("URL  = %s\n", auth.VerificationURL)
	fmt.Printf("Code = %s\n", auth.UserCode)
	time.Sleep(time.Second * 10)
	fmt.Printf("The processus is waiting for this validation ")
	for {
		token, err = api.PoolToken(auth.DeviceCode)
		if err != nil {
			fmt.Printf(".")
			time.Sleep(time.Second * 10)
		} else {
			break
		}
	}
	fmt.Printf("Authorization was successful, saving received token.\n")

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
	fmt.Printf("Token has been successfully refreshed, saving new token\n")

	return token, saveToken(token)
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
		ownedByMe := "false"
		if file.OwnedByMe {
			ownedByMe = "true"
		}
		fmt.Printf("%-34s %15s %-24s %-5s %s\n", file.ID, file.Size, file.CreatedTime, ownedByMe, file.Name)
	}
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

	fmt.Printf("ID               : %v\n", resp.ID)
	fmt.Printf("Name             : %v\n", resp.Name)
	fmt.Printf("MimeType         : %v\n", resp.MimeType)
	fmt.Printf("Description      : %v\n", resp.Description)
	fmt.Printf("Trashed          : %v\n", resp.Trashed)
	fmt.Printf("Version          : %v\n", resp.Version)
	fmt.Printf("Created Time     : %v\n", resp.CreatedTime)
	fmt.Printf("Modified Time    : %v\n", resp.ModifiedTime)
	fmt.Printf("Shared           : %v\n", resp.Shared)
	fmt.Printf("Owned By Me      : %v\n", resp.OwnedByMe)
	fmt.Printf("File Extension   : %v\n", resp.FileExtension)
	fmt.Printf("MD5 Checksum     : %v\n", resp.MD5Checksum)
	fmt.Printf("Size             : %v\n", resp.Size)
	fmt.Printf("Bytes Used       : %v\n", resp.QuotaBytesUsed)
	fmt.Printf("IsApp Authorized : %v\n", resp.IsAppAuthorized)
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
	data, err := os.ReadFile(filename)
	if err != nil {
		log.Panic(err)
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

	resp, err := api.Upload(data, id)
	if err != nil {
		log.Panic(err)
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
		log.Panic(err)
	}
	return os.WriteFile(filename, resp, 0644)
}
