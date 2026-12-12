package main

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"testing"
	"time"
)

// instantly records the requested delays without waiting for them.
func instantly(delays *[]time.Duration) func(time.Duration) <-chan time.Time {
	return func(d time.Duration) <-chan time.Time {
		*delays = append(*delays, d)
		ch := make(chan time.Time, 1)
		ch <- time.Time{}
		return ch
	}
}

func TestPollToken(t *testing.T) {
	t.Parallel()

	const (
		s       = time.Second
		pending = `{"error":"authorization_pending"}`
		success = `{"access_token":"access","refresh_token":"refresh","expires_in":3600}`
	)
	type answer struct {
		status int // 0 stands for a connection failure.
		body   string
	}

	tests := map[string]struct {
		interval  time.Duration
		answers   []answer
		delays    []time.Duration
		errorCode string // Empty when a token is expected.
	}{
		"pending": {
			interval: 7 * s,
			answers:  []answer{{428, pending}, {428, pending}, {200, success}},
			delays:   []time.Duration{7 * s, 7 * s, 7 * s},
		},
		"default interval": {
			answers: []answer{{200, success}},
			delays:  []time.Duration{5 * s},
		},
		"slow down": {
			interval: 5 * s,
			answers:  []answer{{403, `{"error":"slow_down"}`}, {429, ""}, {200, success}},
			delays:   []time.Duration{5 * s, 10 * s, 15 * s},
		},
		"temporary failures": {
			interval: 5 * s,
			// restc retries a failed connection once, hence two failures for the first poll.
			answers: []answer{{0, ""}, {0, ""}, {503, "<html>"}, {200, success}},
			delays:  []time.Duration{5 * s, 10 * s, 20 * s},
		},
		"access denied": {
			interval:  5 * s,
			answers:   []answer{{428, pending}, {403, `{"error":"access_denied"}`}},
			delays:    []time.Duration{5 * s, 5 * s},
			errorCode: "access_denied",
		},
		"wrong secret": {
			interval:  5 * s,
			answers:   []answer{{401, `{"error":"invalid_client"}`}},
			delays:    []time.Duration{5 * s},
			errorCode: "invalid_client",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			calls := 0
			api := fakeAPI(func(*http.Request) (*http.Response, error) {
				if calls >= len(tt.answers) {
					t.Error("polled too many times")
					return reply(http.StatusBadRequest, "application/json", `{"error":"invalid_grant"}`), nil
				}
				next := tt.answers[calls]
				calls++
				if next.status == 0 {
					return nil, errors.New("connection refused")
				}
				return reply(next.status, "application/json", next.body), nil
			})

			var delays []time.Duration
			token, err := pollToken(t.Context(), api, "device", tt.interval, instantly(&delays))

			if !slices.Equal(delays, tt.delays) {
				t.Errorf("waited %v, want %v", delays, tt.delays)
			}
			if tt.errorCode == "" {
				if err != nil || token.RefreshToken != "refresh" {
					t.Fatalf("got %v, %v", token, err)
				}
				return
			}
			var apiErr *APIError
			if !errors.As(err, &apiErr) || apiErr.Code != tt.errorCode {
				t.Fatalf("got %v, want error code %q", err, tt.errorCode)
			}
		})
	}
}

func TestPollTokenExpired(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	never := func(time.Duration) <-chan time.Time { return nil }

	_, err := pollToken(ctx, nil, "device", time.Second, never)
	if !errors.Is(err, errCodeExpired) {
		t.Fatalf("got %v, want %v", err, errCodeExpired)
	}
}
