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
	list := &ResourceList{}
	if err := thiz.query(ctx, "GET", reqURL, params, list); err != nil {
		return nil, err
	}

	return list, nil
}

func (thiz *GDriveAPIImpl) Delete(id string) error {
	reqURL := fmt.Sprintf("%s%s/%s", basePath, "files", id)
	params := url.Values{"uploadType": {"media"}}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	return thiz.query(ctx, "DELETE", reqURL, params, nil)
}

func (thiz *GDriveAPIImpl) Get(id string) (*Resource, error) {
	reqURL := fmt.Sprintf("%s%s/%s", basePath, "files", id)
	params := url.Values{"fields": {"*"}}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	resource := &Resource{}
	if err := thiz.query(ctx, "GET", reqURL, params, resource); err != nil {
		return nil, err
	}

	return resource, nil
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
	resource := &Resource{}
	if err := thiz.queryWithBody(ctx, "PATCH", reqURL, params, headers, body, resource); err != nil {
		return nil, err
	}

	return resource, nil
}
