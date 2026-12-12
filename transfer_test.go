package main

import (
	"bytes"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/oauth2"
)

type roundTripper func(*http.Request) (*http.Response, error)

func (f roundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// fakeAPI returns a client whose requests are all answered by handler.
func fakeAPI(handler roundTripper) GDriveAPI {
	return NewWithClient(&oauth2.Config{Endpoint: Endpoint}, &http.Client{Transport: handler})
}

func reply(status int, contentType, body string) *http.Response {
	return &http.Response{
		Status:     http.StatusText(status),
		StatusCode: status,
		Header:     http.Header{"Content-Type": {contentType}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func TestDownloadKeepsContentAsIs(t *testing.T) {
	t.Parallel()

	for name, content := range map[string]string{
		"json object": `{"a":1}`,
		"json array":  `[1,2]`,
		"empty":       "",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			api := fakeAPI(func(*http.Request) (*http.Response, error) {
				return reply(http.StatusOK, "application/json", content), nil
			})
			var out bytes.Buffer
			if err := api.Download("id", &out); err != nil {
				t.Fatal(err)
			}
			if out.String() != content {
				t.Fatalf("got %q, want %q", out.String(), content)
			}
		})
	}
}

func TestDownloadTo(t *testing.T) {
	t.Parallel()

	filename := filepath.Join(t.TempDir(), "file.txt")
	if err := os.WriteFile(filename, []byte("previous"), 0o600); err != nil {
		t.Fatal(err)
	}
	assertContent := func(want string) {
		t.Helper()
		got, err := os.ReadFile(filename)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != want {
			t.Fatalf("got %q, want %q", got, want)
		}
		entries, err := os.ReadDir(filepath.Dir(filename))
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != 1 {
			t.Fatalf("temporary file left behind: %v", entries)
		}
	}

	failing := fakeAPI(func(*http.Request) (*http.Response, error) {
		resp := reply(http.StatusOK, "text/plain", "")
		resp.Body = io.NopCloser(io.MultiReader(strings.NewReader("partial"), &brokenReader{}))
		return resp, nil
	})
	if err := downloadTo(failing, "id", filename); err == nil {
		t.Fatal("expected an error")
	}
	assertContent("previous")

	working := fakeAPI(func(*http.Request) (*http.Response, error) {
		return reply(http.StatusOK, "text/plain", "new content"), nil
	})
	if err := downloadTo(working, "id", filename); err != nil {
		t.Fatal(err)
	}
	assertContent("new content")
}

type brokenReader struct{}

func (*brokenReader) Read([]byte) (int, error) { return 0, io.ErrUnexpectedEOF }

func TestUpload(t *testing.T) {
	t.Parallel()

	const session = "https://www.googleapis.com/upload/session/42"

	tests := []struct {
		name, id, content, mimeType, method, path string
	}{
		{"new file", "", "hello", "text/plain", http.MethodPost, "/upload/drive/v3/files"},
		{"overwrite", "abc", "hello", "", http.MethodPatch, "/upload/drive/v3/files/abc"},
		{"empty file", "", "", "", http.MethodPost, "/upload/drive/v3/files"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var calls []*http.Request
			var sent []byte
			api := fakeAPI(func(r *http.Request) (*http.Response, error) {
				calls = append(calls, r)
				if len(calls) == 1 {
					resp := reply(http.StatusOK, "text/plain", "")
					resp.Header.Set("Location", session)
					return resp, nil
				}
				var err error
				sent, err = io.ReadAll(r.Body)
				return reply(http.StatusOK, "application/json", `{"id":"new"}`), err
			})

			resource, err := api.Upload(strings.NewReader(tt.content), int64(len(tt.content)), tt.id, tt.mimeType)
			if err != nil {
				t.Fatal(err)
			}
			if resource.ID != "new" || len(calls) != 2 {
				t.Fatalf("got ID %q after %d calls", resource.ID, len(calls))
			}
			start, put := calls[0], calls[1]
			if start.Method != tt.method || start.URL.Path != tt.path || start.URL.Query().Get("uploadType") != "resumable" {
				t.Fatalf("unexpected session request: %s %s", start.Method, start.URL)
			}
			if put.Method != http.MethodPut || put.URL.String() != session {
				t.Fatalf("unexpected upload request: %s %s", put.Method, put.URL)
			}
			if string(sent) != tt.content || put.ContentLength != int64(len(tt.content)) {
				t.Fatalf("sent %q with length %d", sent, put.ContentLength)
			}
			if got := put.Header.Get("Content-Type"); got != tt.mimeType {
				t.Fatalf("got content type %q, want %q", got, tt.mimeType)
			}
		})
	}
}

func TestErrorResponses(t *testing.T) {
	t.Parallel()

	tests := map[string]struct{ body, want string }{
		"drive":  {`{"error":{"code":404,"message":"File not found"}}`, "Not Found: File not found"},
		"oauth2": {`{"error":"invalid_grant"}`, "Not Found: invalid_grant"},
		"html":   {"<html>", "Not Found"},
		"empty":  {"", "Not Found"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			api := fakeAPI(func(*http.Request) (*http.Response, error) {
				return reply(http.StatusNotFound, "application/json", tt.body), nil
			})
			err := api.Download("id", io.Discard)
			if err == nil || !strings.HasSuffix(err.Error(), tt.want) {
				t.Fatalf("got %v, want a message ending with %q", err, tt.want)
			}
		})
	}
}

func TestRevokeAndForget(t *testing.T) {
	t.Parallel()

	for name, status := range map[string]int{"success": http.StatusOK, "failure": http.StatusBadRequest} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			filename := filepath.Join(t.TempDir(), "temp", tokenFile)
			token := &oauth2.Token{AccessToken: "access", RefreshToken: "refresh"}
			if err := writeToken(filename, token); err != nil {
				t.Fatal(err)
			}

			var sent url.Values
			api := fakeAPI(func(r *http.Request) (*http.Response, error) {
				body, err := io.ReadAll(r.Body)
				if err != nil {
					return nil, err
				}
				sent, err = url.ParseQuery(string(body))
				return reply(status, "application/json", "{}"), err
			})

			err := revokeAndForget(api, token, filename)
			if got := sent.Get("token"); got != "refresh" {
				t.Fatalf("revoked %q, want the refresh token", got)
			}
			_, statErr := os.Stat(filename)
			removed := os.IsNotExist(statErr)
			if succeeded := status == http.StatusOK; succeeded != (err == nil) || succeeded != removed {
				t.Fatalf("err=%v, token file removed=%t", err, removed)
			}
		})
	}
}
