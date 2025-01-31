package main

import (
	"encoding/json"
	"fmt"
	"net/url"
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
	resp, err := thiz.query("GET", reqURL, params, nil, &ResourceList{})
	if err != nil {
		return nil, err
	}
	return resp.(*ResourceList), nil //nolint: forcetypeassert
}

func (thiz *GDriveAPIImpl) Upload(body []byte, id string) (*Resource, error) {
	method := "POST"
	reqURL := fmt.Sprintf("%s%s", uploadPath, "files")
	params := url.Values{"uploadType": {"media"}}
	if len(id) > 0 {
		method = "PATCH"
		reqURL = fmt.Sprintf("%s%s/%s", uploadPath, "files", id)
	}
	resp, err := thiz.query(method, reqURL, params, body, &Resource{})
	if err != nil {
		return nil, err
	}
	return resp.(*Resource), nil //nolint: forcetypeassert
}

func (thiz *GDriveAPIImpl) Download(id string) ([]byte, error) {
	reqURL := fmt.Sprintf("%s%s/%s", basePath, "files", id)
	params := url.Values{"alt": {"media"}}
	resp, err := thiz.query("GET", reqURL, params, nil, &Resource{})
	if err != nil {
		return nil, err
	}
	return resp.([]byte), nil //nolint: forcetypeassert
}

func (thiz *GDriveAPIImpl) Delete(id string) (interface{}, error) {
	reqURL := fmt.Sprintf("%s%s/%s", basePath, "files", id)
	params := url.Values{"uploadType": {"media"}}
	resp, err := thiz.query("DELETE", reqURL, params, nil, nil)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (thiz *GDriveAPIImpl) Get(id string) (*Resource, error) {
	reqURL := fmt.Sprintf("%s%s/%s", basePath, "files", id)
	params := url.Values{"fields": {"*"}}
	resp, err := thiz.query("GET", reqURL, params, nil, &Resource{})
	if err != nil {
		return nil, err
	}
	return resp.(*Resource), nil //nolint: forcetypeassert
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
	resp, err := thiz.doRequest("PATCH", reqURL, params, headers, body, &Resource{})
	if err != nil {
		return nil, err
	}
	return resp.(*Resource), nil //nolint: forcetypeassert
}
