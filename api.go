package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/alex-cos/restc"
	"golang.org/x/oauth2"
)

type GDriveAPIImpl struct {
	client     *restc.Client
	httpClient *http.Client
	config     *oauth2.Config
}

func New(config *oauth2.Config) GDriveAPI {
	return NewWithClient(config, http.DefaultClient)
}

func NewWithClient(config *oauth2.Config, httpClient *http.Client) GDriveAPI {
	client := restc.NewWithClient("", httpClient)

	return &GDriveAPIImpl{
		client:     client,
		httpClient: httpClient,
		config:     config,
	}
}

// query sends a request without body. See queryWithBody.
func (thiz *GDriveAPIImpl) query(
	ctx context.Context,
	method,
	reqURL string,
	values url.Values,
	out any,
) error {
	return thiz.queryWithBody(ctx, method, reqURL, values, map[string]string{}, nil, out)
}

// queryWithBody sends a request and decodes the JSON response into out.
// A nil out means that the response body is of no interest.
func (thiz *GDriveAPIImpl) queryWithBody(
	ctx context.Context,
	method string,
	reqURL string,
	values url.Values,
	headers map[string]string,
	body []byte,
	out any,
) error {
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
		return fmt.Errorf("failed to execute request: %w", err)
	}
	if resp.IsError() {
		return responseError(resp.StatusCode(), resp.Status(), resp.Bytes())
	}

	if out == nil {
		return nil
	}
	if err := json.Unmarshal(resp.Bytes(), out); err != nil {
		return fmt.Errorf("failed to decode JSON from response of type %q: %w", resp.ContentType(), err)
	}
	return nil
}
