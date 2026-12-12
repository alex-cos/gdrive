package main

import (
	"io"
	"path/filepath"
	"strings"
	"testing"

	"github.com/urfave/cli/v2"
	"golang.org/x/oauth2"
)

// probe runs the application with a command which only records its configuration.
func probe(args ...string) (*oauth2.Config, error) {
	var got *oauth2.Config

	app := newApp()
	app.Writer = io.Discard
	app.Commands = []*cli.Command{{
		Name:  "probe",
		Flags: credentialFlags(false),
		Action: withConfig(func(_ *cli.Context, conf *oauth2.Config) error {
			got = conf
			return nil
		}),
	}}
	err := app.Run(append([]string{"gdrive"}, args...))
	return got, err
}

func TestCredentials(t *testing.T) {
	tests := []struct {
		name, args, envID, envSecret, wantID, wantSecret string
	}{
		{"after the command", "probe --id a --secret b", "", "", "a", "b"},
		{"before the command", "--id a --secret b probe", "", "", "a", "b"},
		{"short names after", "probe -i a -s b", "", "", "a", "b"},
		{"short names before", "-i a -s b probe", "", "", "a", "b"},
		{"split", "--id a probe --secret b", "", "", "a", "b"},
		{"environment", "probe", "e", "f", "e", "f"},
		{"flag before beats environment", "--id a probe", "e", "f", "a", "f"},
		{"flag after beats environment", "probe --id a", "e", "f", "a", "f"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("EA_GDRIVE_CLIENT_ID", tt.envID)
			t.Setenv("EA_GDRIVE_CLIENT_SECRET", tt.envSecret)

			conf, err := probe(strings.Fields(tt.args)...)
			if err != nil {
				t.Fatal(err)
			}
			if conf.ClientID != tt.wantID || conf.ClientSecret != tt.wantSecret {
				t.Fatalf("got %q/%q, want %q/%q", conf.ClientID, conf.ClientSecret, tt.wantID, tt.wantSecret)
			}
		})
	}
}

func TestMissingCredentials(t *testing.T) {
	t.Setenv("EA_GDRIVE_CLIENT_ID", "")
	t.Setenv("EA_GDRIVE_CLIENT_SECRET", "")

	conf, err := probe("probe", "--id", "a")
	if err == nil || conf != nil {
		t.Fatalf("expected an error, got %v", conf)
	}
}

func TestTokenPath(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	got := tokenPathFor(filepath.Join(root, "bin", "gdrive"))
	if want := filepath.Join(root, "temp", "token.json"); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
