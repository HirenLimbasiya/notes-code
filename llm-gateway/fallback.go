package gateway

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// A chain lives in config, e.g. for one feature:
// anthropic/<model> -> openai/<model> -> gemini/<model>.
type Target struct {
	Provider string
	Model    string
}

// Worth another try: rate limits, provider errors and timeouts.
// A 400 is our fault and would fail the same way everywhere.
func retryable(err error) bool {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.Status == 429 || apiErr.Status >= 500
	}
	return errors.Is(err, context.DeadlineExceeded)
}

// ChatWithFallback tries each target twice, then moves down the chain. It
// returns the target that answered, so cost is charged to the model that ran.
func (g *Gateway) ChatWithFallback(ctx context.Context, chain []Target, req ChatRequest) (ChatResponse, Target, error) {
	var lastErr error
	for _, t := range chain {
		for attempt := 0; attempt < 2; attempt++ {
			attemptCtx, cancel := context.WithTimeout(ctx, g.attemptTimeout)
			r := req
			r.Model = t.Model
			resp, err := g.Chat(attemptCtx, t.Provider, r)
			cancel()
			if err == nil {
				return resp, t, nil
			}
			lastErr = err
			if ctx.Err() != nil || !retryable(err) {
				return ChatResponse{}, t, err
			}
			if attempt == 0 {
				if err := wait(ctx, backoff(err)); err != nil {
					return ChatResponse{}, t, err
				}
			}
		}
	}
	return ChatResponse{}, Target{}, fmt.Errorf("every target in the chain failed: %w", lastErr)
}

// Honour Retry-After when the provider sends one, within reason.
func backoff(err error) time.Duration {
	var apiErr *APIError
	if errors.As(err, &apiErr) && apiErr.RetryAfter > 0 && apiErr.RetryAfter <= 10*time.Second {
		return apiErr.RetryAfter
	}
	return 500 * time.Millisecond
}

func wait(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}
