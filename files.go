package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"time"
)

const (
	basePath   = "https://www.googleapis.com/drive/v3/"
	uploadPath = "https://www.googleapis.com/upload/drive/v3/"
)

func (thiz *GDriveAPIImpl) List(f string) (*ResourceList, error) {
	reqURL := fmt.Sprintf("%s%s", basePath, "files")
	params := url.Values{"fields": {"*"}}
	if len(f) > 0 {
		params.Add("q", f)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	resp, err := thiz.query(ctx, "GET", reqURL, params, &ResourceList{})
	if err != nil {
		return nil, err
	}
	return resp.(*ResourceList), nil
}

func (thiz *GDriveAPIImpl) Upload(body []byte, id, mimeType string) (*Resource, error) {
	method := "POST"
	reqURL := fmt.Sprintf("%s%s", uploadPath, "files")
	params := url.Values{"uploadType": {"media"}}
	headers := map[string]string{}
	if mimeType != "" {
		headers["Content-Type"] = mimeType
	}
	if len(id) > 0 {
		method = "PATCH"
		reqURL = fmt.Sprintf("%s%s/%s", uploadPath, "files", id)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	resp, err := thiz.queryWithBody(ctx, method, reqURL, params, headers, body, &Resource{})
	if err != nil {
		return nil, err
	}
	return resp.(*Resource), nil
}

func (thiz *GDriveAPIImpl) Download(id string) ([]byte, error) {
	reqURL := fmt.Sprintf("%s%s/%s", basePath, "files", id)
	params := url.Values{"alt": {"media"}}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	resp, err := thiz.query(ctx, "GET", reqURL, params, &Resource{})
	if err != nil {
		return nil, err
	}
	return resp.([]byte), nil
}

func (thiz *GDriveAPIImpl) Delete(id string) (any, error) {
	reqURL := fmt.Sprintf("%s%s/%s", basePath, "files", id)
	params := url.Values{"uploadType": {"media"}}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	resp, err := thiz.query(ctx, "DELETE", reqURL, params, nil)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (thiz *GDriveAPIImpl) Get(id string) (*Resource, error) {
	reqURL := fmt.Sprintf("%s%s/%s", basePath, "files", id)
	params := url.Values{"fields": {"*"}}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	resp, err := thiz.query(ctx, "GET", reqURL, params, &Resource{})
	if err != nil {
		return nil, err
	}
	return resp.(*Resource), nil
}

func (thiz *GDriveAPIImpl) Rename(id, name string) (*Resource, error) {
	reqURL := fmt.Sprintf("%s%s/%s", basePath, "files", id)
	params := url.Values{"fields": {"*"}}

	values := struct {
		Name string `json:"name"`
	}{
		Name: name,
	}
	body, err := json.Marshal(&values)
	if err != nil {
		return nil, err
	}
	headers := map[string]string{"Content-Type": "application/json"}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	resp, err := thiz.queryWithBody(ctx, "PATCH", reqURL, params, headers, body, &Resource{})
	if err != nil {
		return nil, err
	}
	return resp.(*Resource), nil
}
