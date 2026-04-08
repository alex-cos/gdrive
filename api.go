package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/alex-cos/restc"
	"golang.org/x/oauth2"
)

type GDriveAPIImpl struct {
	client *restc.Client
	config *oauth2.Config
}

func New(config *oauth2.Config) GDriveAPI {
	return NewWithClient(config, http.DefaultClient)
}

func NewWithClient(config *oauth2.Config, httpClient *http.Client) GDriveAPI {
	client := restc.NewWithClient("", httpClient)

	return &GDriveAPIImpl{
		client: client,
		config: config,
	}
}

func (thiz *GDriveAPIImpl) query(
	ctx context.Context,
	method,
	reqURL string,
	values url.Values,
	typ any,
) (any, error) {
	resp, err := thiz.queryWithBody(ctx, method, reqURL, values, map[string]string{}, nil, typ)
	return resp, err
}

func (thiz *GDriveAPIImpl) queryWithBody(
	ctx context.Context,
	method string,
	reqURL string,
	values url.Values,
	headers map[string]string,
	body []byte,
	typ any,
) (any, error) {
	req := restc.NewRequest(method, reqURL).SetBody(body)
	if values != nil {
		req.SetQueryParamsFromValues(values)
	}
	for key, value := range headers {
		req.SetHeader(key, value)
	}

	// Execute request
	resp, err := thiz.client.ExecuteWithContext(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	if resp.IsError() {
		if len(resp.Bytes()) > 0 {
			var errStruct map[string]any
			err = json.Unmarshal(resp.Bytes(), &errStruct)
			if err != nil {
				return nil, fmt.Errorf("failed to decode JSON from error: %w", err)
			}
			msg, ok := errStruct["error"]
			if ok {
				return nil, fmt.Errorf("remote host returned an error: %s", msg)
			}
		}
		return nil, fmt.Errorf("return an error response: %w", err)
	}

	if strings.Contains(resp.ContentType(), restc.TypeApplicationJSON) {
		if typ != nil {
			jsonData := typ
			err = json.Unmarshal(resp.Bytes(), &jsonData)
			if err != nil {
				return nil, fmt.Errorf("failed to decode JSON from structured data: %w", err)
			}
			return jsonData, nil
		} else {
			var jsonResp any
			err = json.Unmarshal(resp.Bytes(), &jsonResp)
			if err != nil {
				return nil, fmt.Errorf("failed to decode JSON from raw data: %w", err)
			}
			return jsonResp, nil
		}
	}
	return resp.Bytes(), nil
}
