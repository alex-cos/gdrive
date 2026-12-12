package main

import (
	"net/http"
	"slices"
	"testing"
)

func TestListFollowsAllPages(t *testing.T) {
	t.Parallel()

	// A page may be empty and still be followed by others.
	pages := map[string]string{
		"":   `{"files":[{"id":"a"},{"id":"b"}],"nextPageToken":"p2"}`,
		"p2": `{"files":[],"nextPageToken":"p3","incompleteSearch":true}`,
		"p3": `{"files":[{"id":"c"}]}`,
	}
	api := fakeAPI(func(r *http.Request) (*http.Response, error) {
		if got := r.URL.Query().Get("q"); got != "trashed = false" {
			t.Errorf("got query %q on page %q", got, r.URL.Query().Get("pageToken"))
		}
		return reply(http.StatusOK, "application/json", pages[r.URL.Query().Get("pageToken")]), nil
	})

	list, err := api.List(listQuery(""))
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for i := range list.Files {
		ids = append(ids, list.Files[i].ID)
	}
	if !slices.Equal(ids, []string{"a", "b", "c"}) || !list.IncompleteSearch {
		t.Fatalf("got %v, incomplete=%t", ids, list.IncompleteSearch)
	}
}

func TestListFailsOnAnyPage(t *testing.T) {
	t.Parallel()

	api := fakeAPI(func(r *http.Request) (*http.Response, error) {
		if r.URL.Query().Get("pageToken") == "" {
			return reply(http.StatusOK, "application/json", `{"files":[{"id":"a"}],"nextPageToken":"p2"}`), nil
		}
		return reply(http.StatusInternalServerError, "text/plain", ""), nil
	})

	if list, err := api.List(""); err == nil {
		t.Fatalf("expected an error, got a partial list of %d files", len(list.Files))
	}
}

func TestListQuery(t *testing.T) {
	t.Parallel()

	tests := map[string]struct{ filter, want string }{
		"no filter":  {"", "trashed = false"},
		"plain":      {"report", "trashed = false and name contains 'report'"},
		"apostrophe": {"l'été", `trashed = false and name contains 'l\'été'`},
		"backslash":  {`a\' or 'b`, `trashed = false and name contains 'a\\\' or \'b'`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if got := listQuery(tt.filter); got != tt.want {
				t.Fatalf("got %s, want %s", got, tt.want)
			}
		})
	}
}
