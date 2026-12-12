package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// maxErrorSize bounds what is read from the body of an error response.
const maxErrorSize = 1 << 20

// File contents are streamed with net/http rather than restc, which holds whole
// bodies in memory and applies a timeout to the complete exchange.

// Upload sends content to Drive through a resumable upload session. When id is
// not empty, the content of the existing file is replaced.
func (thiz *GDriveAPIImpl) Upload(content io.Reader, size int64, id, mimeType string) (*Resource, error) {
	session, err := thiz.startUpload(size, id, mimeType)
	if err != nil {
		return nil, err
	}

	// A zero ContentLength with a body means "unknown length", hence NoBody.
	var body io.Reader = http.NoBody
	if size > 0 {
		body = io.LimitReader(content, size)
	}
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPut, session, body)
	if err != nil {
		return nil, fmt.Errorf("failed to build upload request: %w", err)
	}
	req.ContentLength = size
	if mimeType != "" {
		req.Header.Set("Content-Type", mimeType)
	}

	resp, err := thiz.do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	resource := &Resource{}
	if err := json.NewDecoder(resp.Body).Decode(resource); err != nil {
		return nil, fmt.Errorf("failed to decode JSON from upload response: %w", err)
	}
	return resource, nil
}

// startUpload opens a resumable upload session and returns its URL.
func (thiz *GDriveAPIImpl) startUpload(size int64, id, mimeType string) (string, error) {
	method := http.MethodPost
	reqURL := uploadPath + "files"
	if id != "" {
		method = http.MethodPatch
		reqURL += "/" + url.PathEscape(id)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, reqURL+"?uploadType=resumable", http.NoBody)
	if err != nil {
		return "", fmt.Errorf("failed to build upload request: %w", err)
	}
	req.Header.Set("X-Upload-Content-Length", strconv.FormatInt(size, 10))
	if mimeType != "" {
		req.Header.Set("X-Upload-Content-Type", mimeType)
	}

	resp, err := thiz.do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	session := resp.Header.Get("Location")
	if session == "" {
		return "", errors.New("the response is malformed: no upload session URL")
	}
	return session, nil
}

// Download writes the content of the file with the given ID to w.
func (thiz *GDriveAPIImpl) Download(id string, w io.Writer) error {
	reqURL := basePath + "files/" + url.PathEscape(id) + "?alt=media"
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, reqURL, http.NoBody)
	if err != nil {
		return fmt.Errorf("failed to build download request: %w", err)
	}

	resp, err := thiz.do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if _, err := io.Copy(w, resp.Body); err != nil {
		return fmt.Errorf("failed to download file: %w", err)
	}
	return nil
}

// do sends req and turns an HTTP error status into an error.
// On success, the caller must close the response body.
func (thiz *GDriveAPIImpl) do(req *http.Request) (*http.Response, error) {
	resp, err := thiz.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	if resp.StatusCode >= http.StatusBadRequest {
		defer resp.Body.Close()
		body, err := io.ReadAll(io.LimitReader(resp.Body, maxErrorSize))
		if err != nil {
			return nil, fmt.Errorf("remote host returned an error: %s: %w", resp.Status, err)
		}
		return nil, responseError(resp.StatusCode, resp.Status, body)
	}
	return resp, nil
}

// APIError is an error response of the remote host.
type APIError struct {
	StatusCode int
	Status     string
	Code       string // OAuth 2.0 error code, empty for Drive errors.
	Message    string
}

func (e *APIError) Error() string {
	if e.Message == "" {
		return "remote host returned an error: " + e.Status
	}
	return fmt.Sprintf("remote host returned an error: %s: %s", e.Status, e.Message)
}

// responseError describes an error response. Google returns either
// {"error": "code"} or {"error": {"message": "text"}}.
func responseError(statusCode int, status string, body []byte) error {
	apiErr := &APIError{StatusCode: statusCode, Status: status, Code: "", Message: ""}
	var payload struct {
		Error any `json:"error"`
	}
	if err := json.Unmarshal(body, &payload); err == nil {
		switch detail := payload.Error.(type) {
		case string:
			apiErr.Code, apiErr.Message = detail, detail
		case map[string]any:
			if message, ok := detail["message"].(string); ok {
				apiErr.Message = message
			}
		}
	}
	return apiErr
}
