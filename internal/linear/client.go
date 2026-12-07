package linear

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const DefaultEndpoint = "https://api.linear.app/graphql"

// ErrNotFound indicates the requested Linear entity does not exist or has been deleted.
var ErrNotFound = errors.New("linear: entity not found")

// Config configures a Client instance.
type Config struct {
	APIKey         string
	Endpoint       string
	MaxConcurrency int
	MaxRetries     int
	HTTPClient     *http.Client
}

// Client is a concurrency-bounded, rate-limit-aware Linear GraphQL client.
type Client struct {
	apiKey     string
	endpoint   string
	maxRetries int
	httpClient *http.Client
	sem        chan struct{}
}

// NewClient constructs a Linear GraphQL Client with sensible defaults.
func NewClient(cfg Config) (*Client, error) {
	if strings.TrimSpace(cfg.APIKey) == "" {
		return nil, errors.New("linear API key is required")
	}
	endpoint := strings.TrimSpace(cfg.Endpoint)
	if endpoint == "" {
		endpoint = DefaultEndpoint
	}
	maxConc := cfg.MaxConcurrency
	if maxConc <= 0 {
		maxConc = 4
	}
	maxRetries := cfg.MaxRetries
	if maxRetries < 0 {
		maxRetries = 0
	} else if cfg.MaxRetries == 0 {
		maxRetries = 5
	}
	httpClient := cfg.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 30 * time.Second}
	}

	return &Client{
		apiKey:     strings.TrimSpace(cfg.APIKey),
		endpoint:   endpoint,
		maxRetries: maxRetries,
		httpClient: httpClient,
		sem:        make(chan struct{}, maxConc),
	}, nil
}

type graphQLRequest struct {
	Query     string         `json:"query"`
	Variables map[string]any `json:"variables,omitempty"`
}

type graphQLError struct {
	Message    string         `json:"message"`
	Extensions map[string]any `json:"extensions,omitempty"`
}

type graphQLResponse struct {
	Data   json.RawMessage `json:"data"`
	Errors []graphQLError  `json:"errors"`
}

func (e graphQLError) code() string {
	if e.Extensions == nil {
		return ""
	}
	if c, ok := e.Extensions["code"].(string); ok {
		return c
	}
	return ""
}

func (e graphQLError) isNotFound() bool {
	code := strings.ToUpper(e.code())
	if code == "NOT_FOUND" || code == "ENTITY_NOT_FOUND" {
		return true
	}
	msg := strings.ToLower(e.Message)
	return strings.Contains(msg, "entity not found") || strings.Contains(msg, "not found")
}

func (e graphQLError) isRateLimited() bool {
	code := strings.ToUpper(e.code())
	if code == "RATELIMITED" || code == "RATE_LIMITED" {
		return true
	}
	return strings.Contains(strings.ToLower(e.Message), "rate limit")
}

// authHeaderValue passes personal API keys raw (without "Bearer "), while preserving explicit "Bearer " OAuth tokens.
func authHeaderValue(apiKey string) string {
	trimmed := strings.TrimSpace(apiKey)
	if len(trimmed) > 7 && strings.EqualFold(trimmed[:7], "Bearer ") {
		return trimmed
	}
	return trimmed
}

func (c *Client) Do(ctx context.Context, query string, variables map[string]any, out any) error {
	payload := graphQLRequest{
		Query:     query,
		Variables: variables,
	}
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal graphql request: %w", err)
	}

	var lastErr error
	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}

		waitDur, retryable, err := c.doOnce(ctx, bodyBytes, out)
		if err == nil {
			return nil
		}
		lastErr = err
		if !retryable || attempt == c.maxRetries {
			return err
		}

		if waitDur <= 0 {
			waitDur = backoffDuration(attempt)
		}
		timer := time.NewTimer(waitDur)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
	return lastErr
}

func (c *Client) doOnce(ctx context.Context, bodyBytes []byte, out any) (time.Duration, bool, error) {
	select {
	case c.sem <- struct{}{}:
		defer func() { <-c.sem }()
	case <-ctx.Done():
		return 0, false, ctx.Err()
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return 0, false, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", authHeaderValue(c.apiKey))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, true, fmt.Errorf("http request failed: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, true, fmt.Errorf("read response body: %w", err)
	}

	if resp.StatusCode == http.StatusNotFound {
		return 0, false, ErrNotFound
	}
	if resp.StatusCode == http.StatusTooManyRequests ||
		resp.StatusCode == http.StatusBadGateway ||
		resp.StatusCode == http.StatusServiceUnavailable ||
		resp.StatusCode == http.StatusGatewayTimeout {
		wait := parseRetryWait(resp.Header)
		return wait, true, fmt.Errorf("linear api HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(respBytes)))
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return 0, false, fmt.Errorf("linear api HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(respBytes)))
	}

	var gqlResp graphQLResponse
	if err := json.Unmarshal(respBytes, &gqlResp); err != nil {
		return 0, false, fmt.Errorf("decode graphql response: %w", err)
	}

	if len(gqlResp.Errors) > 0 {
		msgs := make([]string, 0, len(gqlResp.Errors))
		rateLimited := false
		notFound := false
		for _, ge := range gqlResp.Errors {
			msgs = append(msgs, ge.Message)
			if ge.isRateLimited() {
				rateLimited = true
			}
			if ge.isNotFound() {
				notFound = true
			}
		}
		if rateLimited {
			return parseRetryWait(resp.Header), true, fmt.Errorf("linear rate limited: %s", strings.Join(msgs, "; "))
		}
		if notFound {
			return 0, false, fmt.Errorf("%w: %s", ErrNotFound, strings.Join(msgs, "; "))
		}
		return 0, false, fmt.Errorf("linear graphql error: %s", strings.Join(msgs, "; "))
	}

	if out != nil && len(gqlResp.Data) > 0 {
		if err := json.Unmarshal(gqlResp.Data, out); err != nil {
			return 0, false, fmt.Errorf("decode graphql data: %w", err)
		}
	}
	return 0, false, nil
}

func parseRetryWait(h http.Header) time.Duration {
	if ra := strings.TrimSpace(h.Get("Retry-After")); ra != "" {
		if secs, err := strconv.Atoi(ra); err == nil && secs > 0 {
			return time.Duration(secs) * time.Second
		}
		if t, err := http.ParseTime(ra); err == nil {
			if d := time.Until(t); d > 0 {
				return d
			}
		}
	}
	for _, key := range []string{"X-RateLimit-Requests-Reset", "X-RateLimit-Complexity-Reset"} {
		if val := strings.TrimSpace(h.Get(key)); val != "" {
			if ms, err := strconv.ParseInt(val, 10, 64); err == nil && ms > 0 {
				var target time.Time
				if ms > 1e12 {
					target = time.UnixMilli(ms)
				} else {
					target = time.Unix(ms, 0)
				}
				if d := time.Until(target); d > 0 && d <= 2*time.Minute {
					return d
				}
			}
		}
	}
	return 0
}

func backoffDuration(attempt int) time.Duration {
	base := 250 * time.Millisecond
	mult := math.Pow(2, float64(attempt))
	d := time.Duration(float64(base) * mult)
	if d > 15*time.Second {
		return 15 * time.Second
	}
	return d
}

// GetOrganization fetches the authenticated Linear workspace metadata and settings.
func (c *Client) GetOrganization(ctx context.Context) (*Organization, error) {
	var data struct {
		Organization *Organization `json:"organization"`
	}
	if err := c.Do(ctx, QueryOrganization, nil, &data); err != nil {
		return nil, err
	}
	if data.Organization == nil {
		return nil, ErrNotFound
	}
	return data.Organization, nil
}

// UpdateOrganization updates global Linear workspace settings.
func (c *Client) UpdateOrganization(ctx context.Context, input map[string]any) (*Organization, error) {
	var data struct {
		OrganizationUpdate struct {
			Success      bool          `json:"success"`
			Organization *Organization `json:"organization"`
		} `json:"organizationUpdate"`
	}
	if err := c.Do(ctx, MutationOrganizationUpdate, map[string]any{"input": input}, &data); err != nil {
		return nil, err
	}
	if !data.OrganizationUpdate.Success || data.OrganizationUpdate.Organization == nil {
		return nil, errors.New("organizationUpdate returned success=false")
	}
	return data.OrganizationUpdate.Organization, nil
}

// GetTeam fetches a single team by UUID.
func (c *Client) GetTeam(ctx context.Context, id string) (*Team, error) {
	var data struct {
		Team *Team `json:"team"`
	}
	if err := c.Do(ctx, QueryTeam, map[string]any{"id": id}, &data); err != nil {
		return nil, err
	}
	if data.Team == nil {
		return nil, ErrNotFound
	}
	return data.Team, nil
}

// GetTeamByKey finds an active team by its short key (e.g. "ENG").
func (c *Client) GetTeamByKey(ctx context.Context, key string) (*Team, error) {
	var data struct {
		Teams struct {
			Nodes []Team `json:"nodes"`
		} `json:"teams"`
	}
	if err := c.Do(ctx, QueryTeamsByKey, map[string]any{"key": key}, &data); err != nil {
		return nil, err
	}
	for i := range data.Teams.Nodes {
		if data.Teams.Nodes[i].ArchivedAt == nil {
			return &data.Teams.Nodes[i], nil
		}
	}
	return nil, fmt.Errorf("%w: team with key %q", ErrNotFound, key)
}

// ListTeams lists all teams in the workspace, handling cursor pagination.
func (c *Client) ListTeams(ctx context.Context) ([]Team, error) {
	var all []Team
	var after *string

	for {
		vars := map[string]any{"first": 100}
		if after != nil {
			vars["after"] = *after
		}
		var data struct {
			Teams struct {
				Nodes    []Team   `json:"nodes"`
				PageInfo PageInfo `json:"pageInfo"`
			} `json:"teams"`
		}
		if err := c.Do(ctx, QueryTeams, vars, &data); err != nil {
			return nil, err
		}
		all = append(all, data.Teams.Nodes...)
		if !data.Teams.PageInfo.HasNextPage || data.Teams.PageInfo.EndCursor == nil {
			break
		}
		after = data.Teams.PageInfo.EndCursor
	}
	return all, nil
}

// CreateTeam creates a new Linear team.
func (c *Client) CreateTeam(ctx context.Context, input map[string]any, copyFromTeamID *string) (*Team, error) {
	vars := map[string]any{"input": input}
	if copyFromTeamID != nil && *copyFromTeamID != "" {
		vars["copySettingsFromTeamId"] = *copyFromTeamID
	}
	var data struct {
		TeamCreate struct {
			Success bool  `json:"success"`
			Team    *Team `json:"team"`
		} `json:"teamCreate"`
	}
	if err := c.Do(ctx, MutationTeamCreate, vars, &data); err != nil {
		return nil, err
	}
	if !data.TeamCreate.Success || data.TeamCreate.Team == nil {
		return nil, errors.New("teamCreate returned success=false")
	}
	return data.TeamCreate.Team, nil
}

// UpdateTeam updates a team by UUID.
func (c *Client) UpdateTeam(ctx context.Context, id string, input map[string]any) (*Team, error) {
	var data struct {
		TeamUpdate struct {
			Success bool  `json:"success"`
			Team    *Team `json:"team"`
		} `json:"teamUpdate"`
	}
	if err := c.Do(ctx, MutationTeamUpdate, map[string]any{"id": id, "input": input}, &data); err != nil {
		return nil, err
	}
	if !data.TeamUpdate.Success || data.TeamUpdate.Team == nil {
		return nil, errors.New("teamUpdate returned success=false")
	}
	return data.TeamUpdate.Team, nil
}

// UpdateTeamWithRetry handles Linear's brief eventual consistency right after teamCreate.
func (c *Client) UpdateTeamWithRetry(ctx context.Context, id string, input map[string]any) (*Team, error) {
	var lastErr error
	for attempt := 0; attempt < 4; attempt++ {
		team, err := c.UpdateTeam(ctx, id, input)
		if err == nil {
			return team, nil
		}
		if !errors.Is(err, ErrNotFound) {
			return nil, err
		}
		lastErr = err
		timer := time.NewTimer(time.Duration(attempt+1) * 200 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, ctx.Err()
		case <-timer.C:
		}
	}
	return nil, lastErr
}

// DeleteTeam deletes (archives with 30-day grace period) a team by UUID.
func (c *Client) DeleteTeam(ctx context.Context, id string) error {
	var data struct {
		TeamDelete struct {
			Success bool `json:"success"`
		} `json:"teamDelete"`
	}
	if err := c.Do(ctx, MutationTeamDelete, map[string]any{"id": id}, &data); err != nil {
		return err
	}
	if !data.TeamDelete.Success {
		return errors.New("teamDelete returned success=false")
	}
	return nil
}

// GetWorkflowState fetches a single workflow state by UUID.
func (c *Client) GetWorkflowState(ctx context.Context, id string) (*WorkflowState, error) {
	var data struct {
		WorkflowState *WorkflowState `json:"workflowState"`
	}
	if err := c.Do(ctx, QueryWorkflowState, map[string]any{"id": id}, &data); err != nil {
		return nil, err
	}
	if data.WorkflowState == nil {
		return nil, ErrNotFound
	}
	return data.WorkflowState, nil
}

// ListWorkflowStates lists all workflow states matching a filter, handling cursor pagination.
func (c *Client) ListWorkflowStates(ctx context.Context, filter map[string]any) ([]WorkflowState, error) {
	var all []WorkflowState
	var after *string

	for {
		vars := map[string]any{"first": 100}
		if filter != nil {
			vars["filter"] = filter
		}
		if after != nil {
			vars["after"] = *after
		}
		var data struct {
			WorkflowStates struct {
				Nodes    []WorkflowState `json:"nodes"`
				PageInfo PageInfo        `json:"pageInfo"`
			} `json:"workflowStates"`
		}
		if err := c.Do(ctx, QueryWorkflowStates, vars, &data); err != nil {
			return nil, err
		}
		all = append(all, data.WorkflowStates.Nodes...)
		if !data.WorkflowStates.PageInfo.HasNextPage || data.WorkflowStates.PageInfo.EndCursor == nil {
			break
		}
		after = data.WorkflowStates.PageInfo.EndCursor
	}
	return all, nil
}

// CreateWorkflowState creates a workflow state.
func (c *Client) CreateWorkflowState(ctx context.Context, input map[string]any) (*WorkflowState, error) {
	var data struct {
		WorkflowStateCreate struct {
			Success       bool           `json:"success"`
			WorkflowState *WorkflowState `json:"workflowState"`
		} `json:"workflowStateCreate"`
	}
	if err := c.Do(ctx, MutationWorkflowStateCreate, map[string]any{"input": input}, &data); err != nil {
		return nil, err
	}
	if !data.WorkflowStateCreate.Success || data.WorkflowStateCreate.WorkflowState == nil {
		return nil, errors.New("workflowStateCreate returned success=false")
	}
	return data.WorkflowStateCreate.WorkflowState, nil
}

// UpdateWorkflowState updates a workflow state by UUID.
func (c *Client) UpdateWorkflowState(ctx context.Context, id string, input map[string]any) (*WorkflowState, error) {
	var data struct {
		WorkflowStateUpdate struct {
			Success       bool           `json:"success"`
			WorkflowState *WorkflowState `json:"workflowState"`
		} `json:"workflowStateUpdate"`
	}
	if err := c.Do(ctx, MutationWorkflowStateUpdate, map[string]any{"id": id, "input": input}, &data); err != nil {
		return nil, err
	}
	if !data.WorkflowStateUpdate.Success || data.WorkflowStateUpdate.WorkflowState == nil {
		return nil, errors.New("workflowStateUpdate returned success=false")
	}
	return data.WorkflowStateUpdate.WorkflowState, nil
}

// ArchiveWorkflowState archives a workflow state by UUID.
func (c *Client) ArchiveWorkflowState(ctx context.Context, id string) error {
	var data struct {
		WorkflowStateArchive struct {
			Success bool `json:"success"`
		} `json:"workflowStateArchive"`
	}
	if err := c.Do(ctx, MutationWorkflowStateArchive, map[string]any{"id": id}, &data); err != nil {
		return err
	}
	if !data.WorkflowStateArchive.Success {
		return errors.New("workflowStateArchive returned success=false")
	}
	return nil
}

// GetIssueLabel fetches an issue label by UUID.
func (c *Client) GetIssueLabel(ctx context.Context, id string) (*IssueLabel, error) {
	var data struct {
		IssueLabel *IssueLabel `json:"issueLabel"`
	}
	if err := c.Do(ctx, QueryIssueLabel, map[string]any{"id": id}, &data); err != nil {
		return nil, err
	}
	if data.IssueLabel == nil {
		return nil, ErrNotFound
	}
	return data.IssueLabel, nil
}

// ListIssueLabels lists all issue labels matching a filter, handling cursor pagination.
func (c *Client) ListIssueLabels(ctx context.Context, filter map[string]any) ([]IssueLabel, error) {
	var all []IssueLabel
	var after *string

	for {
		vars := map[string]any{"first": 100}
		if filter != nil {
			vars["filter"] = filter
		}
		if after != nil {
			vars["after"] = *after
		}
		var data struct {
			IssueLabels struct {
				Nodes    []IssueLabel `json:"nodes"`
				PageInfo PageInfo     `json:"pageInfo"`
			} `json:"issueLabels"`
		}
		if err := c.Do(ctx, QueryIssueLabels, vars, &data); err != nil {
			return nil, err
		}
		all = append(all, data.IssueLabels.Nodes...)
		if !data.IssueLabels.PageInfo.HasNextPage || data.IssueLabels.PageInfo.EndCursor == nil {
			break
		}
		after = data.IssueLabels.PageInfo.EndCursor
	}
	return all, nil
}

// CreateIssueLabel creates a workspace or team issue label.
func (c *Client) CreateIssueLabel(ctx context.Context, input map[string]any, replaceTeamLabels *bool) (*IssueLabel, error) {
	vars := map[string]any{"input": input}
	if replaceTeamLabels != nil {
		vars["replaceTeamLabels"] = *replaceTeamLabels
	}
	var data struct {
		IssueLabelCreate struct {
			Success    bool        `json:"success"`
			IssueLabel *IssueLabel `json:"issueLabel"`
		} `json:"issueLabelCreate"`
	}
	if err := c.Do(ctx, MutationIssueLabelCreate, vars, &data); err != nil {
		return nil, err
	}
	if !data.IssueLabelCreate.Success || data.IssueLabelCreate.IssueLabel == nil {
		return nil, errors.New("issueLabelCreate returned success=false")
	}
	return data.IssueLabelCreate.IssueLabel, nil
}

// UpdateIssueLabel updates an issue label by UUID.
func (c *Client) UpdateIssueLabel(ctx context.Context, id string, input map[string]any, replaceTeamLabels *bool) (*IssueLabel, error) {
	vars := map[string]any{"id": id, "input": input}
	if replaceTeamLabels != nil {
		vars["replaceTeamLabels"] = *replaceTeamLabels
	}
	var data struct {
		IssueLabelUpdate struct {
			Success    bool        `json:"success"`
			IssueLabel *IssueLabel `json:"issueLabel"`
		} `json:"issueLabelUpdate"`
	}
	if err := c.Do(ctx, MutationIssueLabelUpdate, vars, &data); err != nil {
		return nil, err
	}
	if !data.IssueLabelUpdate.Success || data.IssueLabelUpdate.IssueLabel == nil {
		return nil, errors.New("issueLabelUpdate returned success=false")
	}
	return data.IssueLabelUpdate.IssueLabel, nil
}

// DeleteIssueLabel deletes an issue label by UUID.
func (c *Client) DeleteIssueLabel(ctx context.Context, id string) error {
	var data struct {
		IssueLabelDelete struct {
			Success bool `json:"success"`
		} `json:"issueLabelDelete"`
	}
	if err := c.Do(ctx, MutationIssueLabelDelete, map[string]any{"id": id}, &data); err != nil {
		return err
	}
	if !data.IssueLabelDelete.Success {
		return errors.New("issueLabelDelete returned success=false")
	}
	return nil
}

// RetireIssueLabel retires an issue label by UUID.
func (c *Client) RetireIssueLabel(ctx context.Context, id string) (*IssueLabel, error) {
	var data struct {
		IssueLabelRetire struct {
			Success    bool        `json:"success"`
			IssueLabel *IssueLabel `json:"issueLabel"`
		} `json:"issueLabelRetire"`
	}
	if err := c.Do(ctx, MutationIssueLabelRetire, map[string]any{"id": id}, &data); err != nil {
		return nil, err
	}
	if !data.IssueLabelRetire.Success || data.IssueLabelRetire.IssueLabel == nil {
		return nil, errors.New("issueLabelRetire returned success=false")
	}
	return data.IssueLabelRetire.IssueLabel, nil
}

// RestoreIssueLabel restores a retired issue label by UUID.
func (c *Client) RestoreIssueLabel(ctx context.Context, id string) (*IssueLabel, error) {
	var data struct {
		IssueLabelRestore struct {
			Success    bool        `json:"success"`
			IssueLabel *IssueLabel `json:"issueLabel"`
		} `json:"issueLabelRestore"`
	}
	if err := c.Do(ctx, MutationIssueLabelRestore, map[string]any{"id": id}, &data); err != nil {
		return nil, err
	}
	if !data.IssueLabelRestore.Success || data.IssueLabelRestore.IssueLabel == nil {
		return nil, errors.New("issueLabelRestore returned success=false")
	}
	return data.IssueLabelRestore.IssueLabel, nil
}

// GetUser fetches a user by UUID.
func (c *Client) GetUser(ctx context.Context, id string) (*User, error) {
	var data struct {
		User *User `json:"user"`
	}
	if err := c.Do(ctx, QueryUser, map[string]any{"id": id}, &data); err != nil {
		return nil, err
	}
	if data.User == nil {
		return nil, ErrNotFound
	}
	return data.User, nil
}

// ListUsers lists workspace users matching optional filters, handling cursor pagination.
func (c *Client) ListUsers(ctx context.Context, filter map[string]any, includeDisabled bool) ([]User, error) {
	var all []User
	var after *string
	for {
		vars := map[string]any{
			"first":           100,
			"includeDisabled": includeDisabled,
		}
		if filter != nil {
			vars["filter"] = filter
		}
		if after != nil {
			vars["after"] = *after
		}
		var data struct {
			Users struct {
				Nodes    []User   `json:"nodes"`
				PageInfo PageInfo `json:"pageInfo"`
			} `json:"users"`
		}
		if err := c.Do(ctx, QueryUsers, vars, &data); err != nil {
			return nil, err
		}
		all = append(all, data.Users.Nodes...)
		if !data.Users.PageInfo.HasNextPage || data.Users.PageInfo.EndCursor == nil {
			break
		}
		after = data.Users.PageInfo.EndCursor
	}
	return all, nil
}

// GetUserByEmail finds an active user by email address.
func (c *Client) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	users, err := c.ListUsers(ctx, map[string]any{
		"email": map[string]any{"eqIgnoreCase": email},
	}, true)
	if err != nil {
		return nil, err
	}
	for i := range users {
		if users[i].ArchivedAt == nil && strings.EqualFold(users[i].Email, email) {
			return &users[i], nil
		}
	}
	return nil, fmt.Errorf("%w: user with email %q", ErrNotFound, email)
}

// GetTeamMembership fetches a team membership by UUID.
func (c *Client) GetTeamMembership(ctx context.Context, id string) (*TeamMembership, error) {
	var data struct {
		TeamMembership *TeamMembership `json:"teamMembership"`
	}
	if err := c.Do(ctx, QueryTeamMembership, map[string]any{"id": id}, &data); err != nil {
		return nil, err
	}
	if data.TeamMembership == nil {
		return nil, ErrNotFound
	}
	return data.TeamMembership, nil
}

// ListTeamMemberships lists all team memberships, handling cursor pagination.
func (c *Client) ListTeamMemberships(ctx context.Context) ([]TeamMembership, error) {
	var all []TeamMembership
	var after *string
	for {
		vars := map[string]any{"first": 100}
		if after != nil {
			vars["after"] = *after
		}
		var data struct {
			TeamMemberships struct {
				Nodes    []TeamMembership `json:"nodes"`
				PageInfo PageInfo         `json:"pageInfo"`
			} `json:"teamMemberships"`
		}
		if err := c.Do(ctx, QueryTeamMemberships, vars, &data); err != nil {
			return nil, err
		}
		all = append(all, data.TeamMemberships.Nodes...)
		if !data.TeamMemberships.PageInfo.HasNextPage || data.TeamMemberships.PageInfo.EndCursor == nil {
			break
		}
		after = data.TeamMemberships.PageInfo.EndCursor
	}
	return all, nil
}

// CreateTeamMembership creates a team membership.
func (c *Client) CreateTeamMembership(ctx context.Context, input map[string]any) (*TeamMembership, error) {
	var data struct {
		TeamMembershipCreate struct {
			Success        bool            `json:"success"`
			TeamMembership *TeamMembership `json:"teamMembership"`
		} `json:"teamMembershipCreate"`
	}
	if err := c.Do(ctx, MutationTeamMembershipCreate, map[string]any{"input": input}, &data); err != nil {
		return nil, err
	}
	if !data.TeamMembershipCreate.Success || data.TeamMembershipCreate.TeamMembership == nil {
		return nil, errors.New("teamMembershipCreate returned success=false")
	}
	return data.TeamMembershipCreate.TeamMembership, nil
}

// UpdateTeamMembership updates a team membership by UUID.
func (c *Client) UpdateTeamMembership(ctx context.Context, id string, input map[string]any) (*TeamMembership, error) {
	var data struct {
		TeamMembershipUpdate struct {
			Success        bool            `json:"success"`
			TeamMembership *TeamMembership `json:"teamMembership"`
		} `json:"teamMembershipUpdate"`
	}
	if err := c.Do(ctx, MutationTeamMembershipUpdate, map[string]any{"id": id, "input": input}, &data); err != nil {
		return nil, err
	}
	if !data.TeamMembershipUpdate.Success || data.TeamMembershipUpdate.TeamMembership == nil {
		return nil, errors.New("teamMembershipUpdate returned success=false")
	}
	return data.TeamMembershipUpdate.TeamMembership, nil
}

// DeleteTeamMembership deletes a team membership by UUID.
func (c *Client) DeleteTeamMembership(ctx context.Context, id string) error {
	var data struct {
		TeamMembershipDelete struct {
			Success bool `json:"success"`
		} `json:"teamMembershipDelete"`
	}
	if err := c.Do(ctx, MutationTeamMembershipDelete, map[string]any{"id": id}, &data); err != nil {
		return err
	}
	if !data.TeamMembershipDelete.Success {
		return errors.New("teamMembershipDelete returned success=false")
	}
	return nil
}

// ListTeamGitAutomationStates lists all git automation states configured for a team.
func (c *Client) ListTeamGitAutomationStates(ctx context.Context, teamID string) ([]GitAutomationState, error) {
	var all []GitAutomationState
	var after *string
	for {
		vars := map[string]any{"teamId": teamID, "first": 50}
		if after != nil {
			vars["after"] = *after
		}
		var data struct {
			Team *struct {
				ID                  string `json:"id"`
				GitAutomationStates struct {
					Nodes    []GitAutomationState `json:"nodes"`
					PageInfo PageInfo             `json:"pageInfo"`
				} `json:"gitAutomationStates"`
			} `json:"team"`
		}
		if err := c.Do(ctx, QueryTeamGitAutomationStates, vars, &data); err != nil {
			return nil, err
		}
		if data.Team == nil {
			return nil, ErrNotFound
		}
		all = append(all, data.Team.GitAutomationStates.Nodes...)
		if !data.Team.GitAutomationStates.PageInfo.HasNextPage || data.Team.GitAutomationStates.PageInfo.EndCursor == nil {
			break
		}
		after = data.Team.GitAutomationStates.PageInfo.EndCursor
	}
	return all, nil
}

// CreateGitAutomationState creates a git automation state rule for a team.
func (c *Client) CreateGitAutomationState(ctx context.Context, input map[string]any) (*GitAutomationState, error) {
	var data struct {
		GitAutomationStateCreate struct {
			Success            bool                `json:"success"`
			GitAutomationState *GitAutomationState `json:"gitAutomationState"`
		} `json:"gitAutomationStateCreate"`
	}
	if err := c.Do(ctx, MutationGitAutomationStateCreate, map[string]any{"input": input}, &data); err != nil {
		return nil, err
	}
	if !data.GitAutomationStateCreate.Success || data.GitAutomationStateCreate.GitAutomationState == nil {
		return nil, errors.New("gitAutomationStateCreate returned success=false")
	}
	return data.GitAutomationStateCreate.GitAutomationState, nil
}

// UpdateGitAutomationState updates a git automation state rule by UUID.
func (c *Client) UpdateGitAutomationState(ctx context.Context, id string, input map[string]any) (*GitAutomationState, error) {
	var data struct {
		GitAutomationStateUpdate struct {
			Success            bool                `json:"success"`
			GitAutomationState *GitAutomationState `json:"gitAutomationState"`
		} `json:"gitAutomationStateUpdate"`
	}
	if err := c.Do(ctx, MutationGitAutomationStateUpdate, map[string]any{"id": id, "input": input}, &data); err != nil {
		return nil, err
	}
	if !data.GitAutomationStateUpdate.Success || data.GitAutomationStateUpdate.GitAutomationState == nil {
		return nil, errors.New("gitAutomationStateUpdate returned success=false")
	}
	return data.GitAutomationStateUpdate.GitAutomationState, nil
}

// DeleteGitAutomationState deletes a git automation state rule by UUID.
func (c *Client) DeleteGitAutomationState(ctx context.Context, id string) error {
	var data struct {
		GitAutomationStateDelete struct {
			Success bool `json:"success"`
		} `json:"gitAutomationStateDelete"`
	}
	if err := c.Do(ctx, MutationGitAutomationStateDelete, map[string]any{"id": id}, &data); err != nil {
		return err
	}
	if !data.GitAutomationStateDelete.Success {
		return errors.New("gitAutomationStateDelete returned success=false")
	}
	return nil
}

// GetWebhook fetches a webhook by UUID.
func (c *Client) GetWebhook(ctx context.Context, id string) (*Webhook, error) {
	var data struct {
		Webhook *Webhook `json:"webhook"`
	}
	if err := c.Do(ctx, QueryWebhook, map[string]any{"id": id}, &data); err != nil {
		return nil, err
	}
	if data.Webhook == nil {
		return nil, ErrNotFound
	}
	return data.Webhook, nil
}

// CreateWebhook creates an outbound webhook.
func (c *Client) CreateWebhook(ctx context.Context, input map[string]any) (*Webhook, error) {
	var data struct {
		WebhookCreate struct {
			Success bool     `json:"success"`
			Webhook *Webhook `json:"webhook"`
		} `json:"webhookCreate"`
	}
	if err := c.Do(ctx, MutationWebhookCreate, map[string]any{"input": input}, &data); err != nil {
		return nil, err
	}
	if !data.WebhookCreate.Success || data.WebhookCreate.Webhook == nil {
		return nil, errors.New("webhookCreate returned success=false")
	}
	return data.WebhookCreate.Webhook, nil
}

// UpdateWebhook updates an outbound webhook by UUID.
func (c *Client) UpdateWebhook(ctx context.Context, id string, input map[string]any) (*Webhook, error) {
	var data struct {
		WebhookUpdate struct {
			Success bool     `json:"success"`
			Webhook *Webhook `json:"webhook"`
		} `json:"webhookUpdate"`
	}
	if err := c.Do(ctx, MutationWebhookUpdate, map[string]any{"id": id, "input": input}, &data); err != nil {
		return nil, err
	}
	if !data.WebhookUpdate.Success || data.WebhookUpdate.Webhook == nil {
		return nil, errors.New("webhookUpdate returned success=false")
	}
	return data.WebhookUpdate.Webhook, nil
}

// DeleteWebhook deletes an outbound webhook by UUID.
func (c *Client) DeleteWebhook(ctx context.Context, id string) error {
	var data struct {
		WebhookDelete struct {
			Success bool `json:"success"`
		} `json:"webhookDelete"`
	}
	if err := c.Do(ctx, MutationWebhookDelete, map[string]any{"id": id}, &data); err != nil {
		return err
	}
	if !data.WebhookDelete.Success {
		return errors.New("webhookDelete returned success=false")
	}
	return nil
}

// GetTemplate fetches a template by UUID.
func (c *Client) GetTemplate(ctx context.Context, id string) (*Template, error) {
	var data struct {
		Template *Template `json:"template"`
	}
	if err := c.Do(ctx, QueryTemplate, map[string]any{"id": id}, &data); err != nil {
		return nil, err
	}
	if data.Template == nil {
		return nil, ErrNotFound
	}
	return data.Template, nil
}

// CreateTemplate creates a template.
func (c *Client) CreateTemplate(ctx context.Context, input map[string]any) (*Template, error) {
	var data struct {
		TemplateCreate struct {
			Success  bool      `json:"success"`
			Template *Template `json:"template"`
		} `json:"templateCreate"`
	}
	if err := c.Do(ctx, MutationTemplateCreate, map[string]any{"input": input}, &data); err != nil {
		return nil, err
	}
	if !data.TemplateCreate.Success || data.TemplateCreate.Template == nil {
		return nil, errors.New("templateCreate returned success=false")
	}
	return data.TemplateCreate.Template, nil
}

// UpdateTemplate updates a template by UUID.
func (c *Client) UpdateTemplate(ctx context.Context, id string, input map[string]any) (*Template, error) {
	var data struct {
		TemplateUpdate struct {
			Success  bool      `json:"success"`
			Template *Template `json:"template"`
		} `json:"templateUpdate"`
	}
	if err := c.Do(ctx, MutationTemplateUpdate, map[string]any{"id": id, "input": input}, &data); err != nil {
		return nil, err
	}
	if !data.TemplateUpdate.Success || data.TemplateUpdate.Template == nil {
		return nil, errors.New("templateUpdate returned success=false")
	}
	return data.TemplateUpdate.Template, nil
}

// DeleteTemplate deletes a template by UUID.
func (c *Client) DeleteTemplate(ctx context.Context, id string) error {
	var data struct {
		TemplateDelete struct {
			Success bool `json:"success"`
		} `json:"templateDelete"`
	}
	if err := c.Do(ctx, MutationTemplateDelete, map[string]any{"id": id}, &data); err != nil {
		return err
	}
	if !data.TemplateDelete.Success {
		return errors.New("templateDelete returned success=false")
	}
	return nil
}

// GetProjectStatus fetches a project status by UUID.
func (c *Client) GetProjectStatus(ctx context.Context, id string) (*ProjectStatus, error) {
	var data struct {
		ProjectStatus *ProjectStatus `json:"projectStatus"`
	}
	if err := c.Do(ctx, QueryProjectStatus, map[string]any{"id": id}, &data); err != nil {
		return nil, err
	}
	if data.ProjectStatus == nil {
		return nil, ErrNotFound
	}
	return data.ProjectStatus, nil
}

// ListProjectStatuses lists all project statuses with cursor pagination.
func (c *Client) ListProjectStatuses(ctx context.Context) ([]ProjectStatus, error) {
	var all []ProjectStatus
	var after *string
	for {
		vars := map[string]any{"first": 100}
		if after != nil {
			vars["after"] = *after
		}
		var data struct {
			ProjectStatuses struct {
				Nodes    []ProjectStatus `json:"nodes"`
				PageInfo PageInfo        `json:"pageInfo"`
			} `json:"projectStatuses"`
		}
		if err := c.Do(ctx, QueryProjectStatuses, vars, &data); err != nil {
			return nil, err
		}
		all = append(all, data.ProjectStatuses.Nodes...)
		if !data.ProjectStatuses.PageInfo.HasNextPage || data.ProjectStatuses.PageInfo.EndCursor == nil {
			break
		}
		after = data.ProjectStatuses.PageInfo.EndCursor
	}
	return all, nil
}

// CreateProjectStatus creates a project status.
func (c *Client) CreateProjectStatus(ctx context.Context, input map[string]any) (*ProjectStatus, error) {
	var data struct {
		ProjectStatusCreate struct {
			Success bool           `json:"success"`
			Status  *ProjectStatus `json:"status"`
		} `json:"projectStatusCreate"`
	}
	if err := c.Do(ctx, MutationProjectStatusCreate, map[string]any{"input": input}, &data); err != nil {
		return nil, err
	}
	if !data.ProjectStatusCreate.Success || data.ProjectStatusCreate.Status == nil {
		return nil, errors.New("projectStatusCreate returned success=false")
	}
	return data.ProjectStatusCreate.Status, nil
}

// UpdateProjectStatus updates a project status by UUID.
func (c *Client) UpdateProjectStatus(ctx context.Context, id string, input map[string]any) (*ProjectStatus, error) {
	var data struct {
		ProjectStatusUpdate struct {
			Success bool           `json:"success"`
			Status  *ProjectStatus `json:"status"`
		} `json:"projectStatusUpdate"`
	}
	if err := c.Do(ctx, MutationProjectStatusUpdate, map[string]any{"id": id, "input": input}, &data); err != nil {
		return nil, err
	}
	if !data.ProjectStatusUpdate.Success || data.ProjectStatusUpdate.Status == nil {
		return nil, errors.New("projectStatusUpdate returned success=false")
	}
	return data.ProjectStatusUpdate.Status, nil
}

// ArchiveProjectStatus archives a project status by UUID.
func (c *Client) ArchiveProjectStatus(ctx context.Context, id string) error {
	var data struct {
		ProjectStatusArchive struct {
			Success bool `json:"success"`
		} `json:"projectStatusArchive"`
	}
	if err := c.Do(ctx, MutationProjectStatusArchive, map[string]any{"id": id}, &data); err != nil {
		return err
	}
	if !data.ProjectStatusArchive.Success {
		return errors.New("projectStatusArchive returned success=false")
	}
	return nil
}

// GetCustomerStatus fetches a customer status by UUID.
func (c *Client) GetCustomerStatus(ctx context.Context, id string) (*CustomerStatus, error) {
	var data struct {
		CustomerStatus *CustomerStatus `json:"customerStatus"`
	}
	if err := c.Do(ctx, QueryCustomerStatus, map[string]any{"id": id}, &data); err != nil {
		return nil, err
	}
	if data.CustomerStatus == nil {
		return nil, ErrNotFound
	}
	return data.CustomerStatus, nil
}

// ListCustomerStatuses lists all customer statuses with cursor pagination.
func (c *Client) ListCustomerStatuses(ctx context.Context) ([]CustomerStatus, error) {
	var all []CustomerStatus
	var after *string
	for {
		vars := map[string]any{"first": 100}
		if after != nil {
			vars["after"] = *after
		}
		var data struct {
			CustomerStatuses struct {
				Nodes    []CustomerStatus `json:"nodes"`
				PageInfo PageInfo         `json:"pageInfo"`
			} `json:"customerStatuses"`
		}
		if err := c.Do(ctx, QueryCustomerStatuses, vars, &data); err != nil {
			return nil, err
		}
		all = append(all, data.CustomerStatuses.Nodes...)
		if !data.CustomerStatuses.PageInfo.HasNextPage || data.CustomerStatuses.PageInfo.EndCursor == nil {
			break
		}
		after = data.CustomerStatuses.PageInfo.EndCursor
	}
	return all, nil
}

// CreateCustomerStatus creates a customer status.
func (c *Client) CreateCustomerStatus(ctx context.Context, input map[string]any) (*CustomerStatus, error) {
	var data struct {
		CustomerStatusCreate struct {
			Success bool            `json:"success"`
			Status  *CustomerStatus `json:"status"`
		} `json:"customerStatusCreate"`
	}
	if err := c.Do(ctx, MutationCustomerStatusCreate, map[string]any{"input": input}, &data); err != nil {
		return nil, err
	}
	if !data.CustomerStatusCreate.Success || data.CustomerStatusCreate.Status == nil {
		return nil, errors.New("customerStatusCreate returned success=false")
	}
	return data.CustomerStatusCreate.Status, nil
}

// UpdateCustomerStatus updates a customer status by UUID.
func (c *Client) UpdateCustomerStatus(ctx context.Context, id string, input map[string]any) (*CustomerStatus, error) {
	var data struct {
		CustomerStatusUpdate struct {
			Success bool            `json:"success"`
			Status  *CustomerStatus `json:"status"`
		} `json:"customerStatusUpdate"`
	}
	if err := c.Do(ctx, MutationCustomerStatusUpdate, map[string]any{"id": id, "input": input}, &data); err != nil {
		return nil, err
	}
	if !data.CustomerStatusUpdate.Success || data.CustomerStatusUpdate.Status == nil {
		return nil, errors.New("customerStatusUpdate returned success=false")
	}
	return data.CustomerStatusUpdate.Status, nil
}

// DeleteCustomerStatus deletes a customer status by UUID.
func (c *Client) DeleteCustomerStatus(ctx context.Context, id string) error {
	var data struct {
		CustomerStatusDelete struct {
			Success bool `json:"success"`
		} `json:"customerStatusDelete"`
	}
	if err := c.Do(ctx, MutationCustomerStatusDelete, map[string]any{"id": id}, &data); err != nil {
		return err
	}
	if !data.CustomerStatusDelete.Success {
		return errors.New("customerStatusDelete returned success=false")
	}
	return nil
}

// GetCustomerTier fetches a customer tier by UUID.
func (c *Client) GetCustomerTier(ctx context.Context, id string) (*CustomerTier, error) {
	var data struct {
		CustomerTier *CustomerTier `json:"customerTier"`
	}
	if err := c.Do(ctx, QueryCustomerTier, map[string]any{"id": id}, &data); err != nil {
		return nil, err
	}
	if data.CustomerTier == nil {
		return nil, ErrNotFound
	}
	return data.CustomerTier, nil
}

// ListCustomerTiers lists all customer tiers with cursor pagination.
func (c *Client) ListCustomerTiers(ctx context.Context) ([]CustomerTier, error) {
	var all []CustomerTier
	var after *string
	for {
		vars := map[string]any{"first": 100}
		if after != nil {
			vars["after"] = *after
		}
		var data struct {
			CustomerTiers struct {
				Nodes    []CustomerTier `json:"nodes"`
				PageInfo PageInfo       `json:"pageInfo"`
			} `json:"customerTiers"`
		}
		if err := c.Do(ctx, QueryCustomerTiers, vars, &data); err != nil {
			return nil, err
		}
		all = append(all, data.CustomerTiers.Nodes...)
		if !data.CustomerTiers.PageInfo.HasNextPage || data.CustomerTiers.PageInfo.EndCursor == nil {
			break
		}
		after = data.CustomerTiers.PageInfo.EndCursor
	}
	return all, nil
}

// CreateCustomerTier creates a customer tier.
func (c *Client) CreateCustomerTier(ctx context.Context, input map[string]any) (*CustomerTier, error) {
	var data struct {
		CustomerTierCreate struct {
			Success bool          `json:"success"`
			Tier    *CustomerTier `json:"tier"`
		} `json:"customerTierCreate"`
	}
	if err := c.Do(ctx, MutationCustomerTierCreate, map[string]any{"input": input}, &data); err != nil {
		return nil, err
	}
	if !data.CustomerTierCreate.Success || data.CustomerTierCreate.Tier == nil {
		return nil, errors.New("customerTierCreate returned success=false")
	}
	return data.CustomerTierCreate.Tier, nil
}

// UpdateCustomerTier updates a customer tier by UUID.
func (c *Client) UpdateCustomerTier(ctx context.Context, id string, input map[string]any) (*CustomerTier, error) {
	var data struct {
		CustomerTierUpdate struct {
			Success bool          `json:"success"`
			Tier    *CustomerTier `json:"tier"`
		} `json:"customerTierUpdate"`
	}
	if err := c.Do(ctx, MutationCustomerTierUpdate, map[string]any{"id": id, "input": input}, &data); err != nil {
		return nil, err
	}
	if !data.CustomerTierUpdate.Success || data.CustomerTierUpdate.Tier == nil {
		return nil, errors.New("customerTierUpdate returned success=false")
	}
	return data.CustomerTierUpdate.Tier, nil
}

// DeleteCustomerTier deletes a customer tier by UUID.
func (c *Client) DeleteCustomerTier(ctx context.Context, id string) error {
	var data struct {
		CustomerTierDelete struct {
			Success bool `json:"success"`
		} `json:"customerTierDelete"`
	}
	if err := c.Do(ctx, MutationCustomerTierDelete, map[string]any{"id": id}, &data); err != nil {
		return err
	}
	if !data.CustomerTierDelete.Success {
		return errors.New("customerTierDelete returned success=false")
	}
	return nil
}

// GetCustomView fetches a custom view by UUID.
func (c *Client) GetCustomView(ctx context.Context, id string) (*CustomView, error) {
	var data struct {
		CustomView *CustomView `json:"customView"`
	}
	if err := c.Do(ctx, QueryCustomView, map[string]any{"id": id}, &data); err != nil {
		return nil, err
	}
	if data.CustomView == nil {
		return nil, ErrNotFound
	}
	return data.CustomView, nil
}

// ListCustomViews lists all custom views with cursor pagination.
func (c *Client) ListCustomViews(ctx context.Context) ([]CustomView, error) {
	var all []CustomView
	var after *string
	for {
		vars := map[string]any{"first": 100}
		if after != nil {
			vars["after"] = *after
		}
		var data struct {
			CustomViews struct {
				Nodes    []CustomView `json:"nodes"`
				PageInfo PageInfo     `json:"pageInfo"`
			} `json:"customViews"`
		}
		if err := c.Do(ctx, QueryCustomViews, vars, &data); err != nil {
			return nil, err
		}
		all = append(all, data.CustomViews.Nodes...)
		if !data.CustomViews.PageInfo.HasNextPage || data.CustomViews.PageInfo.EndCursor == nil {
			break
		}
		after = data.CustomViews.PageInfo.EndCursor
	}
	return all, nil
}

// CreateCustomView creates a custom view.
func (c *Client) CreateCustomView(ctx context.Context, input map[string]any) (*CustomView, error) {
	var data struct {
		CustomViewCreate struct {
			Success    bool        `json:"success"`
			CustomView *CustomView `json:"customView"`
		} `json:"customViewCreate"`
	}
	if err := c.Do(ctx, MutationCustomViewCreate, map[string]any{"input": input}, &data); err != nil {
		return nil, err
	}
	if !data.CustomViewCreate.Success || data.CustomViewCreate.CustomView == nil {
		return nil, errors.New("customViewCreate returned success=false")
	}
	return data.CustomViewCreate.CustomView, nil
}

// UpdateCustomView updates a custom view by UUID.
func (c *Client) UpdateCustomView(ctx context.Context, id string, input map[string]any) (*CustomView, error) {
	var data struct {
		CustomViewUpdate struct {
			Success    bool        `json:"success"`
			CustomView *CustomView `json:"customView"`
		} `json:"customViewUpdate"`
	}
	if err := c.Do(ctx, MutationCustomViewUpdate, map[string]any{"id": id, "input": input}, &data); err != nil {
		return nil, err
	}
	if !data.CustomViewUpdate.Success || data.CustomViewUpdate.CustomView == nil {
		return nil, errors.New("customViewUpdate returned success=false")
	}
	return data.CustomViewUpdate.CustomView, nil
}

// DeleteCustomView deletes a custom view by UUID.
func (c *Client) DeleteCustomView(ctx context.Context, id string) error {
	var data struct {
		CustomViewDelete struct {
			Success bool `json:"success"`
		} `json:"customViewDelete"`
	}
	if err := c.Do(ctx, MutationCustomViewDelete, map[string]any{"id": id}, &data); err != nil {
		return err
	}
	if !data.CustomViewDelete.Success {
		return errors.New("customViewDelete returned success=false")
	}
	return nil
}
