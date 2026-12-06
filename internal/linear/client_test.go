package linear

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func newHandlerHTTPClient(h http.HandlerFunc) *http.Client {
	return &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			rec := httptest.NewRecorder()
			var bodyBytes []byte
			if r.Body != nil {
				bodyBytes, _ = io.ReadAll(r.Body)
			}
			req := httptest.NewRequest(r.Method, r.URL.String(), bytes.NewReader(bodyBytes))
			req.Header = r.Header.Clone()
			h(rec, req)
			return rec.Result(), nil
		}),
	}
}

func TestAuthHeaderFormatting(t *testing.T) {
	if got := authHeaderValue("lin_api_secret"); got != "lin_api_secret" {
		t.Fatalf("expected raw personal API key, got %q", got)
	}
	if got := authHeaderValue("Bearer oauth_token"); got != "Bearer oauth_token" {
		t.Fatalf("expected preserved Bearer prefix, got %q", got)
	}
}

func TestClientRetriesOn429And503(t *testing.T) {
	var attempts atomic.Int32
	var seenAuth string

	hc := newHandlerHTTPClient(func(w http.ResponseWriter, r *http.Request) {
		seenAuth = r.Header.Get("Authorization")
		n := attempts.Add(1)
		switch n {
		case 1:
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`rate limited`))
		case 2:
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`unavailable`))
		default:
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"data":{"organization":{"id":"org-1","name":"Solcreek","urlKey":"solcreek","samlEnabled":false,"scimEnabled":false,"createdAt":"2026-01-01T00:00:00Z","updatedAt":"2026-01-01T00:00:00Z"}}}`))
		}
	})

	client, err := NewClient(Config{
		APIKey:     "lin_api_test",
		Endpoint:   "http://mock.local/graphql",
		MaxRetries: 4,
		HTTPClient: hc,
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	org, err := client.GetOrganization(ctx)
	if err != nil {
		t.Fatalf("GetOrganization: %v", err)
	}
	if seenAuth != "lin_api_test" {
		t.Fatalf("unexpected Authorization header: %q", seenAuth)
	}
	if org.ID != "org-1" || org.URLKey != "solcreek" {
		t.Fatalf("unexpected org: %+v", org)
	}
	if attempts.Load() != 3 {
		t.Fatalf("expected 3 attempts, got %d", attempts.Load())
	}
}

func TestClientNotFoundMapping(t *testing.T) {
	hc := newHandlerHTTPClient(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"errors":[{"message":"Entity not found","extensions":{"code":"NOT_FOUND"}}]}`))
	})

	client, err := NewClient(Config{
		APIKey:     "lin_api_test",
		Endpoint:   "http://mock.local/graphql",
		MaxRetries: 1,
		HTTPClient: hc,
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	_, err = client.GetTeam(context.Background(), "missing-id")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestClientConcurrencyLimit(t *testing.T) {
	var inFlight atomic.Int32
	var maxInFlight atomic.Int32

	hc := newHandlerHTTPClient(func(w http.ResponseWriter, r *http.Request) {
		cur := inFlight.Add(1)
		for {
			prev := maxInFlight.Load()
			if cur <= prev || maxInFlight.CompareAndSwap(prev, cur) {
				break
			}
		}
		time.Sleep(30 * time.Millisecond)
		inFlight.Add(-1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"organization":{"id":"org-1","name":"Solcreek","urlKey":"solcreek","samlEnabled":false,"scimEnabled":false,"createdAt":"2026-01-01T00:00:00Z","updatedAt":"2026-01-01T00:00:00Z"}}}`))
	})

	client, err := NewClient(Config{
		APIKey:         "lin_api_test",
		Endpoint:       "http://mock.local/graphql",
		MaxConcurrency: 2,
		HTTPClient:     hc,
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	errCh := make(chan error, 6)
	for range 6 {
		go func() {
			_, err := client.GetOrganization(context.Background())
			errCh <- err
		}()
	}
	for range 6 {
		if err := <-errCh; err != nil {
			t.Fatalf("concurrent request failed: %v", err)
		}
	}
	if maxInFlight.Load() > 2 {
		t.Fatalf("expected max concurrency <= 2, got %d", maxInFlight.Load())
	}
}
