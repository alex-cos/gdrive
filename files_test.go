package main

import (
	"net/http"
	"testing"
)

// An ID is a single path segment, whatever characters it holds.
func TestFileRequestsEscapeID(t *testing.T) {
	t.Parallel()

	const id = "a/../b?c#d%e f"
	const want = "/drive/v3/files/a%2F..%2Fb%3Fc%23d%25e%20f"

	tests := map[string]func(GDriveAPI) error{
		"get": func(api GDriveAPI) error {
			_, err := api.Get(id)
			return err
		},
		"rename": func(api GDriveAPI) error {
			_, err := api.Rename(id, "name")
			return err
		},
		"delete": func(api GDriveAPI) error {
			return api.Delete(id)
		},
	}
	for name, call := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			api := fakeAPI(func(r *http.Request) (*http.Response, error) {
				if got := r.URL.EscapedPath(); got != want {
					t.Errorf("got path %s, want %s", got, want)
				}
				return reply(http.StatusOK, "application/json", `{}`), nil
			})

			if err := call(api); err != nil {
				t.Fatal(err)
			}
		})
	}
}
