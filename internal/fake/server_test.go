package fake

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/solcreek/terraform-provider-linear/internal/linear"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func newTestClient(t *testing.T, s *Server) *linear.Client {
	t.Helper()
	hc := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			rec := httptest.NewRecorder()
			var bodyBytes []byte
			if r.Body != nil {
				bodyBytes, _ = io.ReadAll(r.Body)
			}
			req := httptest.NewRequest(r.Method, r.URL.String(), bytes.NewReader(bodyBytes))
			req.Header = r.Header.Clone()
			s.ServeHTTP(rec, req)
			return rec.Result(), nil
		}),
	}
	c, err := linear.NewClient(linear.Config{
		APIKey:     "lin_api_fake",
		Endpoint:   "http://fake.local/graphql",
		HTTPClient: hc,
		MaxRetries: 3,
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return c
}

func TestFakeServerLifecycle(t *testing.T) {
	s := New()
	c := newTestClient(t, s)
	ctx := context.Background()

	org, err := c.GetOrganization(ctx)
	if err != nil {
		t.Fatalf("GetOrganization: %v", err)
	}
	if org.URLKey != "solcreek" {
		t.Fatalf("unexpected org: %+v", org)
	}

	team, err := c.CreateTeam(ctx, map[string]any{
		"name":          "Platform",
		"key":           "PLAT",
		"triageEnabled": true,
		"private":       true,
	}, nil)
	if err != nil {
		t.Fatalf("CreateTeam: %v", err)
	}

	// Verify 7 default workflow states seeded (including Duplicate and Triage).
	states, err := c.ListWorkflowStates(ctx, map[string]any{
		"team": map[string]any{"id": map[string]any{"eq": team.ID}},
	})
	if err != nil {
		t.Fatalf("ListWorkflowStates: %v", err)
	}
	if len(states) != 7 {
		t.Fatalf("expected 7 seeded workflow states, got %d", len(states))
	}

	// Eventual consistency retry test on UpdateTeamWithRetry.
	s.InjectTransientNotFoundOnUpdate(team.ID, 2)
	updated, err := c.UpdateTeamWithRetry(ctx, team.ID, map[string]any{
		"autoCloseChildIssues": true,
	})
	if err != nil {
		t.Fatalf("UpdateTeamWithRetry: %v", err)
	}
	if updated.AutoCloseChildIssues == nil || !*updated.AutoCloseChildIssues {
		t.Fatalf("expected autoCloseChildIssues=true")
	}

	// Last state of a type cannot be archived.
	for _, st := range states {
		if st.Type == "started" {
			if err := c.ArchiveWorkflowState(ctx, st.ID); err == nil {
				t.Fatalf("expected archiving last started state to fail")
			}
		}
	}

	// Delete team succeeds since SEED team remains active.
	if err := c.DeleteTeam(ctx, team.ID); err != nil {
		t.Fatalf("DeleteTeam: %v", err)
	}

	// Deleting SEED (last active team) fails.
	seed, err := c.GetTeamByKey(ctx, "SEED")
	if err != nil {
		t.Fatalf("GetTeamByKey(SEED): %v", err)
	}
	if err := c.DeleteTeam(ctx, seed.ID); err == nil {
		t.Fatalf("expected deleting last active team to fail")
	}
	if _, err := c.GetTeam(ctx, "00000000-0000-0000-0000-000000000000"); !errors.Is(err, linear.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
