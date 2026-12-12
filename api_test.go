package main

import (
	"net/http"
	"testing"

	"golang.org/x/oauth2"
)

// decodingCalls lists every call which decodes a JSON response.
func decodingCalls(t *testing.T) map[string]func(GDriveAPI) error {
	t.Helper()

	token := &oauth2.Token{RefreshToken: "refresh"}
	return map[string]func(GDriveAPI) error{
		"list": func(api GDriveAPI) error {
			_, err := api.List("")
			return err
		},
		"info": func(api GDriveAPI) error {
			_, err := api.Get("id")
			return err
		},
		"rename": func(api GDriveAPI) error {
			_, err := api.Rename("id", "name")
			return err
		},
		"authorization": func(api GDriveAPI) error {
			_, err := api.RequestAuthorization()
			return err
		},
		"poll": func(api GDriveAPI) error {
			_, err := api.PoolTokenWithContext(t.Context(), "device")
			return err
		},
		"refresh": func(api GDriveAPI) error {
			_, err := api.RefreshToken(token)
			return err
		},
	}
}

func TestSuccessfulResponseNotJSON(t *testing.T) {
	t.Parallel()

	bodies := map[string]struct{ contentType, body string }{
		"html":            {"text/html", "<html>Sign in to the network</html>"},
		"empty":           {"text/plain", ""},
		"truncated JSON":  {"application/json", `{"id":`},
		"unexpected JSON": {"application/json", `[1,2]`},
	}
	for callName, call := range decodingCalls(t) {
		for bodyName, tt := range bodies {
			t.Run(callName+" "+bodyName, func(t *testing.T) {
				t.Parallel()

				api := fakeAPI(func(*http.Request) (*http.Response, error) {
					return reply(http.StatusOK, tt.contentType, tt.body), nil
				})
				if err := call(api); err == nil {
					t.Fatal("expected an error")
				}
			})
		}
	}
}

func TestSuccessfulResponseJSON(t *testing.T) {
	t.Parallel()

	api := fakeAPI(func(*http.Request) (*http.Response, error) {
		return reply(http.StatusOK, "application/json", `{"id":"abc","access_token":"access"}`), nil
	})

	resource, err := api.Get("abc")
	if err != nil || resource.ID != "abc" {
		t.Fatalf("got %v, %v", resource, err)
	}
	token, err := api.RefreshToken(&oauth2.Token{RefreshToken: "refresh"})
	if err != nil || token.AccessToken != "access" || token.RefreshToken != "refresh" {
		t.Fatalf("got %v, %v", token, err)
	}
}

func TestBodyIsIgnoredWhenNotExpected(t *testing.T) {
	t.Parallel()

	api := fakeAPI(func(*http.Request) (*http.Response, error) {
		return reply(http.StatusNoContent, "text/plain", ""), nil
	})

	if err := api.Delete("id"); err != nil {
		t.Fatal(err)
	}
	if err := api.RevokeToken(&oauth2.Token{AccessToken: "access"}); err != nil {
		t.Fatal(err)
	}
}
