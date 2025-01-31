package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"

	"golang.org/x/oauth2"
)

type GDriveAPIImpl struct {
	client *http.Client
	config *oauth2.Config
}

// New creates a new exchangerates API client.
func New(config *oauth2.Config) GDriveAPI {
	return NewWithClient(config, http.DefaultClient)
}

func NewWithClient(config *oauth2.Config, httpClient *http.Client) GDriveAPI {
	return &GDriveAPIImpl{
		client: httpClient,
		config: config,
	}
}

func (thiz *GDriveAPIImpl) query(
	method,
	reqURL string,
	values url.Values,
	body []byte,
	typ interface{},
) (interface{}, error) {
	headers := map[string]string{}
	resp, err := thiz.doRequest(method, reqURL, values, headers, body, typ)
	return resp, err
}

func (thiz *GDriveAPIImpl) doRequest(method, reqURL string, values url.Values,
	headers map[string]string, body []byte, typ interface{}) (interface{}, error) {
	var (
		reader io.Reader
	)
	if body != nil {
		reader = bytes.NewReader(body)
	}
	ctx := context.Background()
	req, err := http.NewRequestWithContext(ctx, method, reqURL, reader)
	if err != nil {
		return nil, fmt.Errorf("could not execute request #1: %w", err)
	}
	if values != nil {
		req.URL.RawQuery = values.Encode()
	}

	for key, value := range headers {
		req.Header.Add(key, value)
	}

	// Execute request
	resp, err := thiz.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("could not execute request #2: %w", err)
	}
	defer resp.Body.Close()

	// Read request
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("could not execute request #3: %w", err)
	}

	// Check mime type of response
	mimeType, _, err := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if err != nil {
		return nil, fmt.Errorf("could not execute request #4: %w", err)
	}
	if mimeType == "application/json" {
		// Parse request
		var jsonResp interface{}
		err = json.Unmarshal(respBody, &jsonResp)
		if err != nil {
			return nil, fmt.Errorf("could not execute request #5: %w", err)
		}
		// Check for API error
		errStruct, ok := jsonResp.(map[string]interface{})
		if ok {
			msg, ok := errStruct["error"]
			if ok {
				return nil, fmt.Errorf("could not execute request #6: %s", msg)
			}
		}
		if typ != nil {
			jsonData := typ
			err = json.Unmarshal(respBody, &jsonData)
			if err != nil {
				return nil, fmt.Errorf("could not execute request #7: %w", err)
			}
			return jsonData, nil
		}
		return jsonResp, nil
	}
	return respBody, nil
}
