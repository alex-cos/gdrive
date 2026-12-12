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

// List returns every file matching the query f, following all the result pages.
func (thiz *GDriveAPIImpl) List(f string) (*ResourceList, error) {
	params := url.Values{"fields": {"*"}}
	if len(f) > 0 {
		params.Set("q", f)
	}
	all := &ResourceList{}
	for {
		page, err := thiz.listPage(params)
		if err != nil {
			return nil, err
		}
		all.Kind = page.Kind
		all.IncompleteSearch = all.IncompleteSearch || page.IncompleteSearch
		all.Files = append(all.Files, page.Files...)
		if page.NextPageToken == "" {
			return all, nil
		}
		params.Set("pageToken", page.NextPageToken)
	}
}

func (thiz *GDriveAPIImpl) listPage(params url.Values) (*ResourceList, error) {
	reqURL := fmt.Sprintf("%s%s", basePath, "files")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	page := &ResourceList{}
	if err := thiz.query(ctx, "GET", reqURL, params, page); err != nil {
		return nil, err
	}

	return page, nil
}

// fileURL returns the URL of the file id, escaped to remain a single path segment.
func fileURL(id string) string {
	return basePath + "files/" + url.PathEscape(id)
}

func (thiz *GDriveAPIImpl) Delete(id string) error {
	reqURL := fileURL(id)
	params := url.Values{"uploadType": {"media"}}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	return thiz.query(ctx, "DELETE", reqURL, params, nil)
}

func (thiz *GDriveAPIImpl) Get(id string) (*Resource, error) {
	reqURL := fileURL(id)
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
	reqURL := fileURL(id)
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
