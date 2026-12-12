package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"time"

	"golang.org/x/oauth2"
)

const (
	// defaultPollInterval applies when the server does not give one (RFC 8628, section 3.2).
	defaultPollInterval = 5 * time.Second
	// slowDownStep is added to the interval each time the server asks to slow down.
	slowDownStep = 5 * time.Second
	// maxRetryInterval caps the back off after connection or server failures.
	maxRetryInterval = time.Minute
)

var errCodeExpired = errors.New("authorization timeout: device code expired")

// pollToken waits for the user to validate the device code, following RFC 8628, section 3.5.
// It gives up on any answer of the server other than "not yet" or "try again".
func pollToken(
	ctx context.Context,
	api GDriveAPI,
	deviceCode string,
	interval time.Duration,
	after func(time.Duration) <-chan time.Time,
) (*oauth2.Token, error) {
	if interval <= 0 {
		interval = defaultPollInterval
	}
	for {
		select {
		case <-ctx.Done():
			return nil, errCodeExpired
		case <-after(interval):
		}

		// A shorter context keeps a stuck request from blocking the whole wait.
		pollCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		token, err := api.PoolTokenWithContext(pollCtx, deviceCode)
		cancel()
		if err == nil {
			return token, nil
		}
		if ctx.Err() != nil {
			return nil, errCodeExpired
		}

		next, retry := nextPollInterval(interval, err)
		if !retry {
			return nil, fmt.Errorf("authorization failed: %w", err)
		}
		interval = next
		fmt.Fprint(os.Stdout, ".")
	}
}

// nextPollInterval tells whether polling may go on after err, and at which pace.
func nextPollInterval(interval time.Duration, err error) (time.Duration, bool) {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		switch {
		case apiErr.Code == "authorization_pending":
			return interval, true
		case apiErr.Code == "slow_down" || apiErr.StatusCode == http.StatusTooManyRequests:
			return interval + slowDownStep, true
		case apiErr.StatusCode < http.StatusInternalServerError:
			return interval, false
		}
	}
	// No answer, or a server failure: retry less often.
	return max(interval, min(2*interval, maxRetryInterval)), true
}
