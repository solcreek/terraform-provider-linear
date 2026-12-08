package fake

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/solcreek/terraform-provider-linear/internal/linear"
)

// Server is an in-memory fake Linear GraphQL server for offline OpenTofu acceptance and unit tests.
type Server struct {
	mu               sync.Mutex
	org              linear.Organization
	teams            map[string]*linear.Team
	states           map[string]*linear.WorkflowState
	labels           map[string]*linear.IssueLabel
	users            map[string]*linear.User
	memberships      map[string]*linear.TeamMembership
	gitAutomations   map[string]*linear.GitAutomationState
	webhooks         map[string]*linear.Webhook
	templates        map[string]*linear.Template
	projectStatuses  map[string]*linear.ProjectStatus
	customerStatuses map[string]*linear.CustomerStatus
	customerTiers    map[string]*linear.CustomerTier
	customViews      map[string]*linear.CustomView
	seq              int
	clock            time.Time
	HTTPServer       *httptest.Server
	transient429     atomic.Int32
	transient404ID   string
	transient404N    atomic.Int32
}

// New creates a new in-memory fake Linear server with an initial seed organization, default team, and users.
// Note: Call Start() to bind a local HTTP listener if making real HTTP requests.
func New() *Server {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	branchFmt := "feature/{issueIdentifier}-{issueTitle}"
	s := &Server{
		org: linear.Organization{
			ID:                             "11111111-1111-4111-8111-111111111111",
			Name:                           "Solcreek Workspace",
			URLKey:                         "solcreek",
			GitBranchFormat:                &branchFmt,
			GitLinkbackMessagesEnabled:     true,
			GitPublicLinkbackMessagesEnabled: false,
			GitLinkbackDescriptionsEnabled: true,
			SuggestedBranchNameEnabled:     true,
			PullRequestIssueMode:           "suggest",
			PullRequestTourEnabled:         true,
			CustomersEnabled:               true,
			RoadmapEnabled:                 true,
			FeedEnabled:                    true,
			AIDiscussionSummariesEnabled:   true,
			AIThreadSummariesEnabled:       true,
			AITelemetryEnabled:             false,
			GeneratedUpdatesEnabled:        true,
			FiscalYearStartMonth:           0,
			WorkingDays:                    []float64{1, 2, 3, 4, 5},
			ProjectUpdateRemindersDay:      "Friday",
			ProjectUpdateRemindersHour:     14,
			InitiativeUpdateRemindersDay:   "Friday",
			InitiativeUpdateRemindersHour:  14,
			SlackAutoCreateProjectChannel:  false,
			SlackProjectChannelPrefix:      "p-",
			SlackProjectChannelsEnabled:    false,
			SAMLEnabled:                    true,
			SCIMEnabled:                    false,
			CreatedAt:                      now.Format(time.RFC3339),
			UpdatedAt:                      now.Format(time.RFC3339),
		},
		teams:            make(map[string]*linear.Team),
		states:           make(map[string]*linear.WorkflowState),
		labels:           make(map[string]*linear.IssueLabel),
		users:            make(map[string]*linear.User),
		memberships:      make(map[string]*linear.TeamMembership),
		gitAutomations:   make(map[string]*linear.GitAutomationState),
		webhooks:         make(map[string]*linear.Webhook),
		templates:        make(map[string]*linear.Template),
		projectStatuses:  make(map[string]*linear.ProjectStatus),
		customerStatuses: make(map[string]*linear.CustomerStatus),
		customerTiers:    make(map[string]*linear.CustomerTier),
		customViews:      make(map[string]*linear.CustomView),
		clock:            now,
	}
	// Seed one default team so deleting a newly created test team never hits "last active team" unless intended.
	_, _ = s.createTeamLocked(map[string]any{
		"name": "Seed Default",
		"key":  "SEED",
	}, "")
	s.seedPhase2Locked()
	return s
}

// Start starts an httptest.Server backed by this fake Linear GraphQL handler.
func Start() *Server {
	s := New()
	s.HTTPServer = httptest.NewServer(s)
	return s
}

// Close shuts down the underlying httptest.Server if started.
func (s *Server) Close() {
	if s.HTTPServer != nil {
		s.HTTPServer.Close()
	}
}

// URL returns the base URL of the started httptest.Server.
func (s *Server) URL() string {
	if s.HTTPServer == nil {
		return ""
	}
	return s.HTTPServer.URL
}

// InjectTransient429 causes the next n requests to return HTTP 429.
func (s *Server) InjectTransient429(n int32) {
	s.transient429.Store(n)
}

// InjectTransientNotFoundOnUpdate causes the next n teamUpdate calls for teamID to return NOT_FOUND.
func (s *Server) InjectTransientNotFoundOnUpdate(teamID string, n int32) {
	s.mu.Lock()
	s.transient404ID = teamID
	s.mu.Unlock()
	s.transient404N.Store(n)
}

// ArchiveTeamExternal simulates out-of-band team archival in the Linear UI.
func (s *Server) ArchiveTeamExternal(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if t, ok := s.teams[id]; ok {
		ts := s.nextTimeLocked()
		t.ArchivedAt = &ts
		t.UpdatedAt = ts
	}
}

// ArchiveWorkflowStateExternal simulates out-of-band workflow state archival in the Linear UI.
func (s *Server) ArchiveWorkflowStateExternal(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if st, ok := s.states[id]; ok {
		ts := s.nextTimeLocked()
		st.ArchivedAt = &ts
		st.UpdatedAt = ts
	}
}

// DeleteLabelExternal simulates out-of-band label deletion in the Linear UI.
func (s *Server) DeleteLabelExternal(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.labels, id)
}

func (s *Server) nextUUIDLocked(prefix byte) string {
	s.seq++
	return fmt.Sprintf("%08x-0000-4000-8000-%012x", s.seq, int64(prefix)<<40|int64(s.seq))
}

func (s *Server) nextTimeLocked() string {
	s.clock = s.clock.Add(time.Second)
	return s.clock.Format(time.RFC3339)
}

type gqlReq struct {
	Query     string         `json:"query"`
	Variables map[string]any `json:"variables"`
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if strings.TrimSpace(r.Header.Get("Authorization")) == "" {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"errors":[{"message":"Authentication required"}]}`))
		return
	}

	if s.transient429.Load() > 0 && s.transient429.Add(-1) >= 0 {
		w.Header().Set("Retry-After", "0")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"errors":[{"message":"Rate limit exceeded","extensions":{"code":"RATELIMITED"}}]}`))
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	var req gqlReq
	if err := json.Unmarshal(body, &req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	data, gqlErr := s.dispatch(req.Query, req.Variables)
	if gqlErr != nil {
		writeGQLError(w, gqlErr.code, gqlErr.message)
		return
	}
	resp := map[string]any{"data": data}
	_ = json.NewEncoder(w).Encode(resp)
}

type fakeError struct {
	code    string
	message string
}

func writeGQLError(w http.ResponseWriter, code, msg string) {
	errObj := map[string]any{"message": msg}
	if code != "" {
		errObj["extensions"] = map[string]any{"code": code}
	}
	_ = json.NewEncoder(w).Encode(map[string]any{
		"errors": []any{errObj},
	})
}

func (s *Server) dispatch(query string, vars map[string]any) (any, *fakeError) {
	s.mu.Lock()
	defer s.mu.Unlock()

	switch {
	case strings.Contains(query, "query Organization"):
		return map[string]any{"organization": s.org}, nil

	case strings.Contains(query, "query Team("):
		id, _ := vars["id"].(string)
		t, ok := s.teams[id]
		if !ok {
			return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: Team"}
		}
		return map[string]any{"team": cloneTeam(t)}, nil

	case strings.Contains(query, "query TeamsByKey("):
		key, _ := vars["key"].(string)
		var nodes []linear.Team
		for _, t := range s.teams {
			if strings.EqualFold(t.Key, key) && t.ArchivedAt == nil {
				nodes = append(nodes, *cloneTeam(t))
			}
		}
		sort.Slice(nodes, func(i, j int) bool { return nodes[i].ID < nodes[j].ID })
		return map[string]any{"teams": map[string]any{"nodes": nodes}}, nil

	case strings.Contains(query, "query Teams("):
		var nodes []linear.Team
		for _, t := range s.teams {
			if t.ArchivedAt == nil {
				nodes = append(nodes, *cloneTeam(t))
			}
		}
		sort.Slice(nodes, func(i, j int) bool { return nodes[i].ID < nodes[j].ID })
		page, pageInfo := paginate(nodes, vars)
		return map[string]any{
			"teams": map[string]any{
				"nodes":    page,
				"pageInfo": pageInfo,
			},
		}, nil

	case strings.Contains(query, "mutation TeamCreate("):
		input, _ := vars["input"].(map[string]any)
		copyFrom, _ := vars["copySettingsFromTeamId"].(string)
		t, ferr := s.createTeamLocked(input, copyFrom)
		if ferr != nil {
			return nil, ferr
		}
		return map[string]any{
			"teamCreate": map[string]any{
				"success": true,
				"team":    cloneTeam(t),
			},
		}, nil

	case strings.Contains(query, "mutation TeamUpdate("):
		id, _ := vars["id"].(string)
		if id == s.transient404ID && s.transient404N.Load() > 0 && s.transient404N.Add(-1) >= 0 {
			return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: Team"}
		}
		input, _ := vars["input"].(map[string]any)
		t, ferr := s.updateTeamLocked(id, input)
		if ferr != nil {
			return nil, ferr
		}
		return map[string]any{
			"teamUpdate": map[string]any{
				"success": true,
				"team":    cloneTeam(t),
			},
		}, nil

	case strings.Contains(query, "mutation TeamDelete("):
		id, _ := vars["id"].(string)
		if ferr := s.deleteTeamLocked(id); ferr != nil {
			return nil, ferr
		}
		return map[string]any{
			"teamDelete": map[string]any{
				"success":  true,
				"entityId": id,
			},
		}, nil

	case strings.Contains(query, "query WorkflowState("):
		id, _ := vars["id"].(string)
		st, ok := s.states[id]
		if !ok {
			return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: WorkflowState"}
		}
		return map[string]any{"workflowState": cloneWorkflowState(st)}, nil

	case strings.Contains(query, "query WorkflowStates("):
		return s.listWorkflowStatesLocked(vars), nil

	case strings.Contains(query, "mutation WorkflowStateCreate("):
		input, _ := vars["input"].(map[string]any)
		st, ferr := s.createWorkflowStateLocked(input)
		if ferr != nil {
			return nil, ferr
		}
		return map[string]any{
			"workflowStateCreate": map[string]any{
				"success":       true,
				"workflowState": cloneWorkflowState(st),
			},
		}, nil

	case strings.Contains(query, "mutation WorkflowStateUpdate("):
		id, _ := vars["id"].(string)
		input, _ := vars["input"].(map[string]any)
		st, ferr := s.updateWorkflowStateLocked(id, input)
		if ferr != nil {
			return nil, ferr
		}
		return map[string]any{
			"workflowStateUpdate": map[string]any{
				"success":       true,
				"workflowState": cloneWorkflowState(st),
			},
		}, nil

	case strings.Contains(query, "mutation WorkflowStateArchive("):
		id, _ := vars["id"].(string)
		st, ferr := s.archiveWorkflowStateLocked(id)
		if ferr != nil {
			return nil, ferr
		}
		return map[string]any{
			"workflowStateArchive": map[string]any{
				"success": true,
				"entity": map[string]any{
					"id":         st.ID,
					"archivedAt": st.ArchivedAt,
				},
			},
		}, nil

	case strings.Contains(query, "query IssueLabel("):
		id, _ := vars["id"].(string)
		lbl, ok := s.labels[id]
		if !ok {
			return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: IssueLabel"}
		}
		return map[string]any{"issueLabel": cloneIssueLabel(lbl)}, nil

	case strings.Contains(query, "query IssueLabels("):
		return s.listIssueLabelsLocked(vars), nil

	case strings.Contains(query, "mutation IssueLabelCreate("):
		input, _ := vars["input"].(map[string]any)
		lbl, ferr := s.createIssueLabelLocked(input)
		if ferr != nil {
			return nil, ferr
		}
		return map[string]any{
			"issueLabelCreate": map[string]any{
				"success":    true,
				"issueLabel": cloneIssueLabel(lbl),
			},
		}, nil

	case strings.Contains(query, "mutation IssueLabelUpdate("):
		id, _ := vars["id"].(string)
		input, _ := vars["input"].(map[string]any)
		lbl, ferr := s.updateIssueLabelLocked(id, input)
		if ferr != nil {
			return nil, ferr
		}
		return map[string]any{
			"issueLabelUpdate": map[string]any{
				"success":    true,
				"issueLabel": cloneIssueLabel(lbl),
			},
		}, nil

	case strings.Contains(query, "mutation IssueLabelDelete("):
		id, _ := vars["id"].(string)
		if _, ok := s.labels[id]; !ok {
			return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: IssueLabel"}
		}
		delete(s.labels, id)
		return map[string]any{
			"issueLabelDelete": map[string]any{
				"success":  true,
				"entityId": id,
			},
		}, nil

	case strings.Contains(query, "mutation IssueLabelRetire("):
		id, _ := vars["id"].(string)
		lbl, ok := s.labels[id]
		if !ok {
			return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: IssueLabel"}
		}
		ts := s.nextTimeLocked()
		lbl.RetiredAt = &ts
		lbl.UpdatedAt = ts
		return map[string]any{
			"issueLabelRetire": map[string]any{
				"success":    true,
				"issueLabel": cloneIssueLabel(lbl),
			},
		}, nil

	case strings.Contains(query, "mutation IssueLabelRestore("):
		id, _ := vars["id"].(string)
		lbl, ok := s.labels[id]
		if !ok {
			return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: IssueLabel"}
		}
		lbl.RetiredAt = nil
		lbl.UpdatedAt = s.nextTimeLocked()
		return map[string]any{
			"issueLabelRestore": map[string]any{
				"success":    true,
				"issueLabel": cloneIssueLabel(lbl),
			},
		}, nil
	}

	if data, ferr, handled := s.dispatchPhase2Locked(query, vars); handled {
		return data, ferr
	}
	if data, ferr, handled := s.dispatchPhase3Locked(query, vars); handled {
		return data, ferr
	}

	return nil, &fakeError{code: "BAD_USER_INPUT", message: "unsupported GraphQL operation in fake server"}
}

func (s *Server) createTeamLocked(input map[string]any, copyFromTeamID string) (*linear.Team, *fakeError) {
	name, _ := input["name"].(string)
	if strings.TrimSpace(name) == "" {
		return nil, &fakeError{code: "BAD_USER_INPUT", message: "team name is required"}
	}
	key, _ := input["key"].(string)
	if strings.TrimSpace(key) == "" {
		key = strings.ToUpper(strings.ReplaceAll(name, " ", ""))
		if len(key) > 5 {
			key = key[:5]
		}
	}
	for _, existing := range s.teams {
		if existing.ArchivedAt == nil && strings.EqualFold(existing.Key, key) {
			return nil, &fakeError{code: "INPUT_ERROR", message: fmt.Sprintf("Team key %q already exists", key)}
		}
	}

	now := s.nextTimeLocked()
	id := s.nextUUIDLocked('T')
	if explicitID, ok := input["id"].(string); ok && explicitID != "" {
		id = explicitID
	}

	allMembers := true
	joinByDefault := false
	autoCloseChild := false
	autoCloseParent := false
	team := &linear.Team{
		ID:                             id,
		Key:                            key,
		Name:                           name,
		Timezone:                       "America/Los_Angeles",
		Private:                        false,
		Visibility:                     "public",
		AutoArchivePeriod:              6,
		AutoCloseChildIssues:           &autoCloseChild,
		AutoCloseParentIssues:          &autoCloseParent,
		CyclesEnabled:                  false,
		CycleDuration:                  2,
		CycleCooldownTime:              0,
		CycleStartDay:                  1,
		CycleLockToActive:              false,
		CycleIssueAutoAssignStarted:    true,
		CycleIssueAutoAssignCompleted:  true,
		UpcomingCycleCount:             2,
		TriageEnabled:                  false,
		RequirePriorityToLeaveTriage:   false,
		DefaultIssueEstimate:           0,
		IssueEstimationType:            "notUsed",
		IssueEstimationAllowZero:       true,
		IssueEstimationExtended:        false,
		GroupIssueHistory:              true,
		SetIssueSortOrderOnStateChange: "bottom",
		InitiativesEnabled:             false,
		InheritWorkflowStatuses:        false,
		InheritIssueEstimation:         false,
		AIDiscussionSummariesEnabled:   true,
		AIThreadSummariesEnabled:       true,
		AllMembersCanJoin:              &allMembers,
		JoinByDefault:                  &joinByDefault,
		SecuritySettings:               defaultSecuritySettings(),
		CreatedAt:                      now,
		UpdatedAt:                      now,
	}

	if copyFromTeamID != "" {
		src, ok := s.teams[copyFromTeamID]
		if !ok || src.ArchivedAt != nil {
			return nil, &fakeError{code: "NOT_FOUND", message: "copySettingsFromTeamId not found"}
		}
		team.Timezone = src.Timezone
		team.CyclesEnabled = src.CyclesEnabled
		team.CycleDuration = src.CycleDuration
		team.TriageEnabled = src.TriageEnabled
		team.IssueEstimationType = src.IssueEstimationType
	}

	applyTeamFields(team, input)
	if team.Private {
		team.Visibility = "private"
	} else {
		team.Visibility = "public"
	}
	s.teams[team.ID] = team

	// Seed default workflow states like Linear's backend does.
	defaults := []struct {
		name  string
		stype string
		color string
		pos   float64
	}{
		{"Backlog", "backlog", "#bec2c8", 0},
		{"Todo", "unstarted", "#e2e2e2", 0},
		{"In Progress", "started", "#f2c94c", 0},
		{"Done", "completed", "#5e6ad2", 0},
		{"Canceled", "canceled", "#95a2b3", 0},
		{"Duplicate", "duplicate", "#95a2b3", 5},
	}
	if team.TriageEnabled {
		defaults = append(defaults, struct {
			name  string
			stype string
			color string
			pos   float64
		}{"Triage", "triage", "#f2994a", 0})
	}
	for _, d := range defaults {
		sid := s.nextUUIDLocked('S')
		st := &linear.WorkflowState{
			ID:        sid,
			Name:      d.name,
			Type:      d.stype,
			Color:     d.color,
			Position:  d.pos,
			Team:      &linear.Ref{ID: team.ID},
			CreatedAt: now,
			UpdatedAt: now,
		}
		s.states[sid] = st
		if d.stype == "unstarted" && team.DefaultIssueState == nil {
			team.DefaultIssueState = &linear.Ref{ID: sid}
		}
	}

	return team, nil
}

func (s *Server) updateTeamLocked(id string, input map[string]any) (*linear.Team, *fakeError) {
	t, ok := s.teams[id]
	if !ok || t.ArchivedAt != nil {
		return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: Team"}
	}
	if newKey, ok := input["key"].(string); ok && newKey != "" {
		for _, other := range s.teams {
			if other.ID != id && other.ArchivedAt == nil && strings.EqualFold(other.Key, newKey) {
				return nil, &fakeError{code: "INPUT_ERROR", message: fmt.Sprintf("Team key %q already exists", newKey)}
			}
		}
	}
	applyTeamFields(t, input)
	if t.Private {
		t.Visibility = "private"
	} else {
		t.Visibility = "public"
	}
	t.UpdatedAt = s.nextTimeLocked()
	return t, nil
}

func (s *Server) deleteTeamLocked(id string) *fakeError {
	t, ok := s.teams[id]
	if !ok || t.ArchivedAt != nil {
		return &fakeError{code: "NOT_FOUND", message: "Entity not found: Team"}
	}
	activeCount := 0
	for _, existing := range s.teams {
		if existing.ArchivedAt == nil {
			activeCount++
		}
	}
	if activeCount <= 1 {
		return &fakeError{code: "FORBIDDEN", message: "Cannot delete the workspace's last active team"}
	}
	ts := s.nextTimeLocked()
	t.ArchivedAt = &ts
	t.UpdatedAt = ts
	return nil
}

func (s *Server) createWorkflowStateLocked(input map[string]any) (*linear.WorkflowState, *fakeError) {
	teamID, _ := input["teamId"].(string)
	name, _ := input["name"].(string)
	stype, _ := input["type"].(string)
	color, _ := input["color"].(string)

	if _, ok := s.teams[teamID]; !ok {
		return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: Team"}
	}
	if stype == "triage" || stype == "duplicate" {
		return nil, &fakeError{code: "INPUT_ERROR", message: fmt.Sprintf("Cannot create a workflow state with type %s directly", stype)}
	}
	for _, existing := range s.states {
		if existing.ArchivedAt == nil && existing.Team != nil && existing.Team.ID == teamID && strings.EqualFold(existing.Name, name) {
			return nil, &fakeError{code: "INPUT_ERROR", message: fmt.Sprintf("Workflow state %q already exists on team", name)}
		}
	}

	now := s.nextTimeLocked()
	id := s.nextUUIDLocked('S')
	pos := 100.0
	if p, ok := asFloat(input["position"]); ok {
		pos = p
	}
	st := &linear.WorkflowState{
		ID:          id,
		Name:        name,
		Type:        stype,
		Color:       color,
		Description: strPtrOrNil(input, "description"),
		Position:    pos,
		Team:        &linear.Ref{ID: teamID},
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	s.states[id] = st
	return st, nil
}

func (s *Server) updateWorkflowStateLocked(id string, input map[string]any) (*linear.WorkflowState, *fakeError) {
	st, ok := s.states[id]
	if !ok || st.ArchivedAt != nil {
		return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: WorkflowState"}
	}
	if v, ok := input["name"].(string); ok && v != "" {
		st.Name = v
	}
	if v, ok := input["color"].(string); ok && v != "" {
		st.Color = v
	}
	if _, has := input["description"]; has {
		st.Description = strPtrOrNil(input, "description")
	}
	if p, ok := asFloat(input["position"]); ok {
		st.Position = p
	}
	st.UpdatedAt = s.nextTimeLocked()
	return st, nil
}

func (s *Server) archiveWorkflowStateLocked(id string) (*linear.WorkflowState, *fakeError) {
	st, ok := s.states[id]
	if !ok || st.ArchivedAt != nil {
		return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: WorkflowState"}
	}
	// Linear refuses archiving the last active state of its type within a team (when team itself is active).
	if st.Team != nil {
		if team, ok := s.teams[st.Team.ID]; ok && team.ArchivedAt == nil {
			sameTypeActive := 0
			for _, other := range s.states {
				if other.ArchivedAt == nil && other.Team != nil && other.Team.ID == st.Team.ID && other.Type == st.Type {
					sameTypeActive++
				}
			}
			if sameTypeActive <= 1 {
				return nil, &fakeError{code: "INPUT_ERROR", message: fmt.Sprintf("Cannot archive the last remaining %q workflow state in team", st.Type)}
			}
		}
	}
	ts := s.nextTimeLocked()
	st.ArchivedAt = &ts
	st.UpdatedAt = ts
	return st, nil
}

func (s *Server) listWorkflowStatesLocked(vars map[string]any) map[string]any {
	filter, _ := vars["filter"].(map[string]any)
	teamIDFilter := ""
	typeFilter := ""
	nameFilter := ""
	if filter != nil {
		if teamF, ok := filter["team"].(map[string]any); ok {
			if idF, ok := teamF["id"].(map[string]any); ok {
				teamIDFilter, _ = idF["eq"].(string)
			}
		}
		if typeF, ok := filter["type"].(map[string]any); ok {
			typeFilter, _ = typeF["eq"].(string)
		}
		if nameF, ok := filter["name"].(map[string]any); ok {
			nameFilter, _ = nameF["eq"].(string)
		}
	}

	var matched []linear.WorkflowState
	for _, st := range s.states {
		if st.ArchivedAt != nil {
			continue
		}
		if teamIDFilter != "" && (st.Team == nil || st.Team.ID != teamIDFilter) {
			continue
		}
		if typeFilter != "" && st.Type != typeFilter {
			continue
		}
		if nameFilter != "" && !strings.EqualFold(st.Name, nameFilter) {
			continue
		}
		matched = append(matched, *cloneWorkflowState(st))
	}
	sort.Slice(matched, func(i, j int) bool { return matched[i].ID < matched[j].ID })

	page, pageInfo := paginate(matched, vars)
	return map[string]any{
		"workflowStates": map[string]any{
			"nodes":    page,
			"pageInfo": pageInfo,
		},
	}
}

func (s *Server) createIssueLabelLocked(input map[string]any) (*linear.IssueLabel, *fakeError) {
	name, _ := input["name"].(string)
	if strings.TrimSpace(name) == "" {
		return nil, &fakeError{code: "BAD_USER_INPUT", message: "label name is required"}
	}
	teamID, _ := input["teamId"].(string)
	if teamID != "" {
		if _, ok := s.teams[teamID]; !ok {
			return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: Team"}
		}
	}

	for _, existing := range s.labels {
		if existing.ArchivedAt != nil {
			continue
		}
		existingTeam := ""
		if existing.Team != nil {
			existingTeam = existing.Team.ID
		}
		if existingTeam == teamID && strings.EqualFold(existing.Name, name) {
			return nil, &fakeError{code: "INPUT_ERROR", message: fmt.Sprintf("Label %q already exists in scope", name)}
		}
	}

	color, _ := input["color"].(string)
	if color == "" {
		color = "#5e6ad2"
	}
	isGroup, _ := input["isGroup"].(bool)
	var groupType *string
	if isGroup {
		gt := "singleSelect"
		if v, ok := input["groupType"].(string); ok && v != "" {
			gt = v
		}
		groupType = &gt
	}

	var parentRef *linear.Ref
	if pid, ok := input["parentId"].(string); ok && pid != "" {
		parent, ok := s.labels[pid]
		if !ok || !parent.IsGroup {
			return nil, &fakeError{code: "INPUT_ERROR", message: "parentId must reference an existing group label"}
		}
		parentRef = &linear.Ref{ID: pid}
	}

	var teamRef *linear.Ref
	if teamID != "" {
		teamRef = &linear.Ref{ID: teamID}
	}

	now := s.nextTimeLocked()
	id := s.nextUUIDLocked('L')
	lbl := &linear.IssueLabel{
		ID:          id,
		Name:        name,
		Color:       color,
		Description: strPtrOrNil(input, "description"),
		IsGroup:     isGroup,
		GroupType:   groupType,
		Parent:      parentRef,
		Team:        teamRef,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	s.labels[id] = lbl
	return lbl, nil
}

func (s *Server) updateIssueLabelLocked(id string, input map[string]any) (*linear.IssueLabel, *fakeError) {
	lbl, ok := s.labels[id]
	if !ok || lbl.ArchivedAt != nil {
		return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: IssueLabel"}
	}
	if v, ok := input["name"].(string); ok && v != "" {
		lbl.Name = v
	}
	if v, ok := input["color"].(string); ok && v != "" {
		lbl.Color = v
	}
	if _, has := input["description"]; has {
		lbl.Description = strPtrOrNil(input, "description")
	}
	if v, ok := input["isGroup"].(bool); ok {
		lbl.IsGroup = v
		if !v {
			lbl.GroupType = nil
		} else if lbl.GroupType == nil {
			gt := "singleSelect"
			lbl.GroupType = &gt
		}
	}
	if v, has := input["groupType"]; has {
		if v == nil {
			if lbl.IsGroup {
				gt := "singleSelect"
				lbl.GroupType = &gt
			} else {
				lbl.GroupType = nil
			}
		} else if sVal, ok := v.(string); ok {
			lbl.GroupType = &sVal
		}
	}
	if v, has := input["parentId"]; has {
		if v == nil || v == "" {
			lbl.Parent = nil
		} else if pid, ok := v.(string); ok {
			parent, exists := s.labels[pid]
			if !exists || !parent.IsGroup {
				return nil, &fakeError{code: "INPUT_ERROR", message: "parentId must reference an existing group label"}
			}
			lbl.Parent = &linear.Ref{ID: pid}
		}
	}
	lbl.UpdatedAt = s.nextTimeLocked()
	return lbl, nil
}

func (s *Server) listIssueLabelsLocked(vars map[string]any) map[string]any {
	filter, _ := vars["filter"].(map[string]any)
	teamIDFilter := ""
	teamNullOnly := false
	nameFilter := ""
	if filter != nil {
		if teamF, ok := filter["team"].(map[string]any); ok {
			if nullFlag, ok := teamF["null"].(bool); ok && nullFlag {
				teamNullOnly = true
			}
			if idF, ok := teamF["id"].(map[string]any); ok {
				teamIDFilter, _ = idF["eq"].(string)
			}
		}
		if nameF, ok := filter["name"].(map[string]any); ok {
			nameFilter, _ = nameF["eq"].(string)
		}
	}

	var matched []linear.IssueLabel
	for _, lbl := range s.labels {
		if lbl.ArchivedAt != nil {
			continue
		}
		if teamNullOnly && lbl.Team != nil {
			continue
		}
		if teamIDFilter != "" && (lbl.Team == nil || lbl.Team.ID != teamIDFilter) {
			continue
		}
		if nameFilter != "" && !strings.EqualFold(lbl.Name, nameFilter) {
			continue
		}
		matched = append(matched, *cloneIssueLabel(lbl))
	}
	sort.Slice(matched, func(i, j int) bool { return matched[i].ID < matched[j].ID })

	page, pageInfo := paginate(matched, vars)
	return map[string]any{
		"issueLabels": map[string]any{
			"nodes":    page,
			"pageInfo": pageInfo,
		},
	}
}

func paginate[T any](items []T, vars map[string]any) ([]T, linear.PageInfo) {
	first := 100
	if f, ok := asFloat(vars["first"]); ok && int(f) > 0 {
		first = int(f)
	}
	start := 0
	if after, ok := vars["after"].(string); ok && after != "" {
		if idx, err := strconv.Atoi(after); err == nil && idx >= 0 {
			start = idx
		}
	}
	if start >= len(items) {
		return []T{}, linear.PageInfo{HasNextPage: false}
	}
	end := start + first
	hasNext := false
	var endCursor *string
	if end < len(items) {
		hasNext = true
		cur := strconv.Itoa(end)
		endCursor = &cur
	} else {
		end = len(items)
	}
	return items[start:end], linear.PageInfo{HasNextPage: hasNext, EndCursor: endCursor}
}

func defaultSecuritySettings() *linear.TeamSecuritySettings {
	member := "member"
	return &linear.TeamSecuritySettings{
		AgentSkillsManagement: &member,
		AutomationManagement:  &member,
		IssueSharing:          &member,
		LabelManagement:       &member,
		MemberManagement:      &member,
		PinnedViewManagement:  &member,
		TeamManagement:        &member,
		TemplateManagement:    &member,
	}
}

func applyTeamFields(t *linear.Team, input map[string]any) {
	if v, ok := input["key"].(string); ok && v != "" {
		t.Key = v
	}
	if v, ok := input["name"].(string); ok && v != "" {
		t.Name = v
	}
	if _, has := input["description"]; has {
		t.Description = strPtrOrNil(input, "description")
	}
	if _, has := input["icon"]; has {
		t.Icon = strPtrOrNil(input, "icon")
	}
	if _, has := input["color"]; has {
		t.Color = strPtrOrNil(input, "color")
	}
	if v, ok := input["timezone"].(string); ok && v != "" {
		t.Timezone = v
	}
	if v, ok := input["private"].(bool); ok {
		t.Private = v
	}
	if v, has := input["parentId"]; has {
		if v == nil || v == "" {
			t.Parent = nil
		} else if pid, ok := v.(string); ok {
			t.Parent = &linear.Ref{ID: pid}
		}
	}
	if v, ok := asFloat(input["autoArchivePeriod"]); ok {
		t.AutoArchivePeriod = v
	}
	if _, has := input["autoClosePeriod"]; has {
		if v, ok := asFloat(input["autoClosePeriod"]); ok {
			t.AutoClosePeriod = &v
		} else if input["autoClosePeriod"] == nil {
			t.AutoClosePeriod = nil
		}
	}
	if _, has := input["autoCloseStateId"]; has {
		t.AutoCloseStateID = strPtrOrNil(input, "autoCloseStateId")
	}
	if v, ok := input["autoCloseChildIssues"].(bool); ok {
		t.AutoCloseChildIssues = &v
	}
	if v, ok := input["autoCloseParentIssues"].(bool); ok {
		t.AutoCloseParentIssues = &v
	}
	if v, ok := input["cyclesEnabled"].(bool); ok {
		t.CyclesEnabled = v
	}
	if v, ok := asFloat(input["cycleDuration"]); ok {
		t.CycleDuration = v
	}
	if v, ok := asFloat(input["cycleCooldownTime"]); ok {
		t.CycleCooldownTime = v
	}
	if v, ok := asFloat(input["cycleStartDay"]); ok {
		t.CycleStartDay = v
	}
	if v, ok := input["cycleLockToActive"].(bool); ok {
		t.CycleLockToActive = v
	}
	if v, ok := input["cycleIssueAutoAssignStarted"].(bool); ok {
		t.CycleIssueAutoAssignStarted = v
	}
	if v, ok := input["cycleIssueAutoAssignCompleted"].(bool); ok {
		t.CycleIssueAutoAssignCompleted = v
	}
	if v, ok := asFloat(input["upcomingCycleCount"]); ok {
		t.UpcomingCycleCount = v
	}
	if v, ok := input["triageEnabled"].(bool); ok {
		t.TriageEnabled = v
	}
	if v, ok := input["requirePriorityToLeaveTriage"].(bool); ok {
		t.RequirePriorityToLeaveTriage = v
	}
	if v, ok := asFloat(input["defaultIssueEstimate"]); ok {
		t.DefaultIssueEstimate = v
	}
	if v, ok := input["issueEstimationType"].(string); ok && v != "" {
		t.IssueEstimationType = v
	}
	if v, ok := input["issueEstimationAllowZero"].(bool); ok {
		t.IssueEstimationAllowZero = v
	}
	if v, ok := input["issueEstimationExtended"].(bool); ok {
		t.IssueEstimationExtended = v
	}
	if v, ok := input["groupIssueHistory"].(bool); ok {
		t.GroupIssueHistory = v
	}
	if v, ok := input["setIssueSortOrderOnStateChange"].(string); ok && v != "" {
		t.SetIssueSortOrderOnStateChange = v
	}
	if v, ok := input["initiativesEnabled"].(bool); ok {
		t.InitiativesEnabled = v
	}
	if v, ok := input["inheritWorkflowStatuses"].(bool); ok {
		t.InheritWorkflowStatuses = v
	}
	if v, ok := input["inheritIssueEstimation"].(bool); ok {
		t.InheritIssueEstimation = v
	}
	if v, ok := input["aiDiscussionSummariesEnabled"].(bool); ok {
		t.AIDiscussionSummariesEnabled = v
	}
	if v, ok := input["aiThreadSummariesEnabled"].(bool); ok {
		t.AIThreadSummariesEnabled = v
	}
	if v, ok := input["allMembersCanJoin"].(bool); ok {
		t.AllMembersCanJoin = &v
	}
	if v, ok := input["joinByDefault"].(bool); ok {
		t.JoinByDefault = &v
	}
	if v, has := input["defaultIssueStateId"]; has {
		if v == nil || v == "" {
			t.DefaultIssueState = nil
		} else if sid, ok := v.(string); ok {
			t.DefaultIssueState = &linear.Ref{ID: sid}
		}
	}
	if v, has := input["defaultProjectTemplateId"]; has {
		if v == nil || v == "" {
			t.DefaultProjectTemplate = nil
		} else if tid, ok := v.(string); ok {
			t.DefaultProjectTemplate = &linear.Ref{ID: tid}
		}
	}
	if v, has := input["defaultTemplateForMembersId"]; has {
		if v == nil || v == "" {
			t.DefaultTemplateForMembers = nil
		} else if tid, ok := v.(string); ok {
			t.DefaultTemplateForMembers = &linear.Ref{ID: tid}
		}
	}
	if v, has := input["defaultTemplateForNonMembersId"]; has {
		if v == nil || v == "" {
			t.DefaultTemplateForNonMembers = nil
		} else if tid, ok := v.(string); ok {
			t.DefaultTemplateForNonMembers = &linear.Ref{ID: tid}
		}
	}
	if secMap, ok := input["securitySettings"].(map[string]any); ok {
		if t.SecuritySettings == nil {
			t.SecuritySettings = defaultSecuritySettings()
		}
		if v, ok := secMap["agentSkillsManagement"].(string); ok {
			t.SecuritySettings.AgentSkillsManagement = &v
		}
		if v, ok := secMap["automationManagement"].(string); ok {
			t.SecuritySettings.AutomationManagement = &v
		}
		if v, ok := secMap["issueSharing"].(string); ok {
			t.SecuritySettings.IssueSharing = &v
		}
		if v, ok := secMap["labelManagement"].(string); ok {
			t.SecuritySettings.LabelManagement = &v
		}
		if v, ok := secMap["memberManagement"].(string); ok {
			t.SecuritySettings.MemberManagement = &v
		}
		if v, ok := secMap["pinnedViewManagement"].(string); ok {
			t.SecuritySettings.PinnedViewManagement = &v
		}
		if v, ok := secMap["teamManagement"].(string); ok {
			t.SecuritySettings.TeamManagement = &v
		}
		if v, ok := secMap["templateManagement"].(string); ok {
			t.SecuritySettings.TemplateManagement = &v
		}
	}
}

func asFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	default:
		return 0, false
	}
}

func strPtrOrNil(m map[string]any, key string) *string {
	v, ok := m[key]
	if !ok || v == nil {
		return nil
	}
	s, ok := v.(string)
	if !ok {
		return nil
	}
	return &s
}

func cloneTeam(t *linear.Team) *linear.Team {
	cp := *t
	if t.SecuritySettings != nil {
		sec := *t.SecuritySettings
		cp.SecuritySettings = &sec
	}
	return &cp
}

func cloneWorkflowState(st *linear.WorkflowState) *linear.WorkflowState {
	cp := *st
	return &cp
}

func cloneIssueLabel(lbl *linear.IssueLabel) *linear.IssueLabel {
	cp := *lbl
	return &cp
}
