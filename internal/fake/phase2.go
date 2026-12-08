package fake

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/solcreek/terraform-provider-linear/internal/linear"
)

func (s *Server) seedPhase2Locked() {
	now := s.clock.Format("2006-01-02T15:04:05Z07:00")
	s.users["22222222-2222-4222-8222-222222222221"] = &linear.User{
		ID:          "22222222-2222-4222-8222-222222222221",
		Name:        "Alice Admin",
		DisplayName: "Alice",
		Email:       "alice@solcreek.dev",
		Active:      true,
		Admin:       true,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	s.users["22222222-2222-4222-8222-222222222222"] = &linear.User{
		ID:          "22222222-2222-4222-8222-222222222222",
		Name:        "Bob Member",
		DisplayName: "Bob",
		Email:       "bob@solcreek.dev",
		Active:      true,
		Admin:       false,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	s.users["22222222-2222-4222-8222-222222222223"] = &linear.User{
		ID:          "22222222-2222-4222-8222-222222222223",
		Name:        "Grace Guest",
		DisplayName: "Grace",
		Email:       "grace@partner.dev",
		Active:      true,
		Guest:       true,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

func (s *Server) dispatchPhase2Locked(query string, vars map[string]any) (any, *fakeError, bool) {
	switch {
	case strings.Contains(query, "query User("):
		id, _ := vars["id"].(string)
		u, ok := s.users[id]
		if !ok {
			return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: User"}, true
		}
		cp := *u
		return map[string]any{"user": &cp}, nil, true

	case strings.Contains(query, "query Users("):
		return s.listUsersLocked(vars), nil, true

	case strings.Contains(query, "query TeamMembership("):
		id, _ := vars["id"].(string)
		m, ok := s.memberships[id]
		if !ok {
			return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: TeamMembership"}, true
		}
		cp := *m
		return map[string]any{"teamMembership": &cp}, nil, true

	case strings.Contains(query, "query TeamMemberships("):
		var items []linear.TeamMembership
		for _, m := range s.memberships {
			if m.ArchivedAt == nil {
				items = append(items, *m)
			}
		}
		sort.Slice(items, func(i, j int) bool { return items[i].ID < items[j].ID })
		page, pageInfo := paginate(items, vars)
		return map[string]any{"teamMemberships": map[string]any{"nodes": page, "pageInfo": pageInfo}}, nil, true

	case strings.Contains(query, "mutation TeamMembershipCreate("):
		input, _ := vars["input"].(map[string]any)
		m, ferr := s.createTeamMembershipLocked(input)
		return map[string]any{"teamMembershipCreate": map[string]any{"success": ferr == nil, "teamMembership": m}}, ferr, true

	case strings.Contains(query, "mutation TeamMembershipUpdate("):
		id, _ := vars["id"].(string)
		input, _ := vars["input"].(map[string]any)
		m, ferr := s.updateTeamMembershipLocked(id, input)
		return map[string]any{"teamMembershipUpdate": map[string]any{"success": ferr == nil, "teamMembership": m}}, ferr, true

	case strings.Contains(query, "mutation TeamMembershipDelete("):
		id, _ := vars["id"].(string)
		if _, ok := s.memberships[id]; !ok {
			return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: TeamMembership"}, true
		}
		delete(s.memberships, id)
		return map[string]any{"teamMembershipDelete": map[string]any{"success": true, "entityId": id}}, nil, true

	case strings.Contains(query, "query TeamGitAutomationStates("):
		teamID, _ := vars["teamId"].(string)
		if _, ok := s.teams[teamID]; !ok {
			return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: Team"}, true
		}
		var items []linear.GitAutomationState
		for _, g := range s.gitAutomations {
			if g.ArchivedAt == nil && g.Team != nil && g.Team.ID == teamID {
				items = append(items, *g)
			}
		}
		sort.Slice(items, func(i, j int) bool { return items[i].ID < items[j].ID })
		page, pageInfo := paginate(items, vars)
		return map[string]any{
			"team": map[string]any{
				"id":                  teamID,
				"gitAutomationStates": map[string]any{"nodes": page, "pageInfo": pageInfo},
			},
		}, nil, true

	case strings.Contains(query, "mutation GitAutomationStateCreate("):
		input, _ := vars["input"].(map[string]any)
		g, ferr := s.createGitAutomationStateLocked(input)
		return map[string]any{"gitAutomationStateCreate": map[string]any{"success": ferr == nil, "gitAutomationState": g}}, ferr, true

	case strings.Contains(query, "mutation GitAutomationStateUpdate("):
		id, _ := vars["id"].(string)
		input, _ := vars["input"].(map[string]any)
		g, ferr := s.updateGitAutomationStateLocked(id, input)
		return map[string]any{"gitAutomationStateUpdate": map[string]any{"success": ferr == nil, "gitAutomationState": g}}, ferr, true

	case strings.Contains(query, "mutation GitAutomationStateDelete("):
		id, _ := vars["id"].(string)
		if _, ok := s.gitAutomations[id]; !ok {
			return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: GitAutomationState"}, true
		}
		delete(s.gitAutomations, id)
		return map[string]any{"gitAutomationStateDelete": map[string]any{"success": true, "entityId": id}}, nil, true

	case strings.Contains(query, "query Webhook("):
		id, _ := vars["id"].(string)
		wh, ok := s.webhooks[id]
		if !ok {
			return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: Webhook"}, true
		}
		cp := *wh
		return map[string]any{"webhook": &cp}, nil, true

	case strings.Contains(query, "query Webhooks("):
		var items []linear.Webhook
		for _, wh := range s.webhooks {
			if wh.ArchivedAt == nil {
				items = append(items, *wh)
			}
		}
		sort.Slice(items, func(i, j int) bool { return items[i].ID < items[j].ID })
		page, pageInfo := paginate(items, vars)
		return map[string]any{"webhooks": map[string]any{"nodes": page, "pageInfo": pageInfo}}, nil, true

	case strings.Contains(query, "mutation WebhookCreate("):
		input, _ := vars["input"].(map[string]any)
		wh, ferr := s.createWebhookLocked(input)
		return map[string]any{"webhookCreate": map[string]any{"success": ferr == nil, "webhook": wh}}, ferr, true

	case strings.Contains(query, "mutation WebhookUpdate("):
		id, _ := vars["id"].(string)
		input, _ := vars["input"].(map[string]any)
		wh, ferr := s.updateWebhookLocked(id, input)
		return map[string]any{"webhookUpdate": map[string]any{"success": ferr == nil, "webhook": wh}}, ferr, true

	case strings.Contains(query, "mutation WebhookDelete("):
		id, _ := vars["id"].(string)
		if _, ok := s.webhooks[id]; !ok {
			return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: Webhook"}, true
		}
		delete(s.webhooks, id)
		return map[string]any{"webhookDelete": map[string]any{"success": true, "entityId": id}}, nil, true

	case strings.Contains(query, "query Template("):
		id, _ := vars["id"].(string)
		tpl, ok := s.templates[id]
		if !ok {
			return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: Template"}, true
		}
		cp := *tpl
		return map[string]any{"template": &cp}, nil, true

	case strings.Contains(query, "query Templates"):
		var items []linear.Template
		for _, tpl := range s.templates {
			if tpl.ArchivedAt == nil {
				items = append(items, *tpl)
			}
		}
		sort.Slice(items, func(i, j int) bool { return items[i].ID < items[j].ID })
		return map[string]any{"templates": items}, nil, true

	case strings.Contains(query, "mutation TemplateCreate("):
		input, _ := vars["input"].(map[string]any)
		tpl, ferr := s.createTemplateLocked(input)
		return map[string]any{"templateCreate": map[string]any{"success": ferr == nil, "template": tpl}}, ferr, true

	case strings.Contains(query, "mutation TemplateUpdate("):
		id, _ := vars["id"].(string)
		input, _ := vars["input"].(map[string]any)
		tpl, ferr := s.updateTemplateLocked(id, input)
		return map[string]any{"templateUpdate": map[string]any{"success": ferr == nil, "template": tpl}}, ferr, true

	case strings.Contains(query, "mutation TemplateDelete("):
		id, _ := vars["id"].(string)
		if _, ok := s.templates[id]; !ok {
			return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: Template"}, true
		}
		delete(s.templates, id)
		return map[string]any{"templateDelete": map[string]any{"success": true, "entityId": id}}, nil, true

	case strings.Contains(query, "query ProjectStatus("):
		id, _ := vars["id"].(string)
		ps, ok := s.projectStatuses[id]
		if !ok {
			return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: ProjectStatus"}, true
		}
		cp := *ps
		return map[string]any{"projectStatus": &cp}, nil, true

	case strings.Contains(query, "query ProjectStatuses("):
		var items []linear.ProjectStatus
		for _, ps := range s.projectStatuses {
			if ps.ArchivedAt == nil {
				items = append(items, *ps)
			}
		}
		sort.Slice(items, func(i, j int) bool { return items[i].ID < items[j].ID })
		page, pageInfo := paginate(items, vars)
		return map[string]any{"projectStatuses": map[string]any{"nodes": page, "pageInfo": pageInfo}}, nil, true

	case strings.Contains(query, "mutation ProjectStatusCreate("):
		input, _ := vars["input"].(map[string]any)
		ps, ferr := s.createProjectStatusLocked(input)
		return map[string]any{"projectStatusCreate": map[string]any{"success": ferr == nil, "status": ps}}, ferr, true

	case strings.Contains(query, "mutation ProjectStatusUpdate("):
		id, _ := vars["id"].(string)
		input, _ := vars["input"].(map[string]any)
		ps, ferr := s.updateProjectStatusLocked(id, input)
		return map[string]any{"projectStatusUpdate": map[string]any{"success": ferr == nil, "status": ps}}, ferr, true

	case strings.Contains(query, "mutation ProjectStatusArchive("):
		id, _ := vars["id"].(string)
		ps, ok := s.projectStatuses[id]
		if !ok || ps.ArchivedAt != nil {
			return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: ProjectStatus"}, true
		}
		ts := s.nextTimeLocked()
		ps.ArchivedAt = &ts
		ps.UpdatedAt = ts
		return map[string]any{"projectStatusArchive": map[string]any{"success": true, "entity": map[string]any{"id": ps.ID, "archivedAt": ps.ArchivedAt}}}, nil, true

	case strings.Contains(query, "query CustomerStatus("):
		id, _ := vars["id"].(string)
		cs, ok := s.customerStatuses[id]
		if !ok {
			return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: CustomerStatus"}, true
		}
		cp := *cs
		return map[string]any{"customerStatus": &cp}, nil, true

	case strings.Contains(query, "query CustomerStatuses("):
		var items []linear.CustomerStatus
		for _, cs := range s.customerStatuses {
			if cs.ArchivedAt == nil {
				items = append(items, *cs)
			}
		}
		sort.Slice(items, func(i, j int) bool { return items[i].ID < items[j].ID })
		page, pageInfo := paginate(items, vars)
		return map[string]any{"customerStatuses": map[string]any{"nodes": page, "pageInfo": pageInfo}}, nil, true

	case strings.Contains(query, "mutation CustomerStatusCreate("):
		input, _ := vars["input"].(map[string]any)
		cs, ferr := s.createCustomerStatusLocked(input)
		return map[string]any{"customerStatusCreate": map[string]any{"success": ferr == nil, "status": cs}}, ferr, true

	case strings.Contains(query, "mutation CustomerStatusUpdate("):
		id, _ := vars["id"].(string)
		input, _ := vars["input"].(map[string]any)
		cs, ferr := s.updateCustomerStatusLocked(id, input)
		return map[string]any{"customerStatusUpdate": map[string]any{"success": ferr == nil, "status": cs}}, ferr, true

	case strings.Contains(query, "mutation CustomerStatusDelete("):
		id, _ := vars["id"].(string)
		if _, ok := s.customerStatuses[id]; !ok {
			return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: CustomerStatus"}, true
		}
		delete(s.customerStatuses, id)
		return map[string]any{"customerStatusDelete": map[string]any{"success": true, "entityId": id}}, nil, true

	case strings.Contains(query, "query CustomerTier("):
		id, _ := vars["id"].(string)
		ct, ok := s.customerTiers[id]
		if !ok {
			return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: CustomerTier"}, true
		}
		cp := *ct
		return map[string]any{"customerTier": &cp}, nil, true

	case strings.Contains(query, "query CustomerTiers("):
		var items []linear.CustomerTier
		for _, ct := range s.customerTiers {
			if ct.ArchivedAt == nil {
				items = append(items, *ct)
			}
		}
		sort.Slice(items, func(i, j int) bool { return items[i].ID < items[j].ID })
		page, pageInfo := paginate(items, vars)
		return map[string]any{"customerTiers": map[string]any{"nodes": page, "pageInfo": pageInfo}}, nil, true

	case strings.Contains(query, "mutation CustomerTierCreate("):
		input, _ := vars["input"].(map[string]any)
		ct, ferr := s.createCustomerTierLocked(input)
		return map[string]any{"customerTierCreate": map[string]any{"success": ferr == nil, "tier": ct}}, ferr, true

	case strings.Contains(query, "mutation CustomerTierUpdate("):
		id, _ := vars["id"].(string)
		input, _ := vars["input"].(map[string]any)
		ct, ferr := s.updateCustomerTierLocked(id, input)
		return map[string]any{"customerTierUpdate": map[string]any{"success": ferr == nil, "tier": ct}}, ferr, true

	case strings.Contains(query, "mutation CustomerTierDelete("):
		id, _ := vars["id"].(string)
		if _, ok := s.customerTiers[id]; !ok {
			return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: CustomerTier"}, true
		}
		delete(s.customerTiers, id)
		return map[string]any{"customerTierDelete": map[string]any{"success": true, "entityId": id}}, nil, true
	}
	return nil, nil, false
}

func (s *Server) listUsersLocked(vars map[string]any) map[string]any {
	includeDisabled, _ := vars["includeDisabled"].(bool)
	emailFilter := ""
	if filter, ok := vars["filter"].(map[string]any); ok {
		if ef, ok := filter["email"].(map[string]any); ok {
			if eq, ok := ef["eqIgnoreCase"].(string); ok {
				emailFilter = eq
			} else if eq, ok := ef["eq"].(string); ok {
				emailFilter = eq
			}
		}
	}
	var items []linear.User
	for _, u := range s.users {
		if u.ArchivedAt != nil {
			continue
		}
		if !includeDisabled && !u.Active {
			continue
		}
		if emailFilter != "" && !strings.EqualFold(u.Email, emailFilter) {
			continue
		}
		items = append(items, *u)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].ID < items[j].ID })
	page, pageInfo := paginate(items, vars)
	return map[string]any{"users": map[string]any{"nodes": page, "pageInfo": pageInfo}}
}

func (s *Server) createTeamMembershipLocked(input map[string]any) (*linear.TeamMembership, *fakeError) {
	teamID, _ := input["teamId"].(string)
	userID, _ := input["userId"].(string)
	if _, ok := s.teams[teamID]; !ok {
		return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: Team"}
	}
	u, ok := s.users[userID]
	if !ok {
		return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: User"}
	}
	for _, m := range s.memberships {
		if m.ArchivedAt == nil && m.Team != nil && m.Team.ID == teamID && m.User != nil && m.User.ID == userID {
			return nil, &fakeError{code: "INPUT_ERROR", message: "User is already a member of this team"}
		}
	}
	now := s.nextTimeLocked()
	id := s.nextUUIDLocked('M')
	owner, _ := input["owner"].(bool)
	sortOrder := 0.0
	if so, ok := asFloat(input["sortOrder"]); ok {
		sortOrder = so
	}
	m := &linear.TeamMembership{
		ID:        id,
		Owner:     owner,
		SortOrder: sortOrder,
		Team:      &linear.Ref{ID: teamID},
		User:      &linear.UserRef{ID: u.ID, Email: u.Email},
		CreatedAt: now,
		UpdatedAt: now,
	}
	s.memberships[id] = m
	cp := *m
	return &cp, nil
}

func (s *Server) updateTeamMembershipLocked(id string, input map[string]any) (*linear.TeamMembership, *fakeError) {
	m, ok := s.memberships[id]
	if !ok || m.ArchivedAt != nil {
		return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: TeamMembership"}
	}
	if v, ok := input["owner"].(bool); ok {
		m.Owner = v
	}
	if v, ok := asFloat(input["sortOrder"]); ok {
		m.SortOrder = v
	}
	m.UpdatedAt = s.nextTimeLocked()
	cp := *m
	return &cp, nil
}

func (s *Server) createGitAutomationStateLocked(input map[string]any) (*linear.GitAutomationState, *fakeError) {
	teamID, _ := input["teamId"].(string)
	event, _ := input["event"].(string)
	if _, ok := s.teams[teamID]; !ok {
		return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: Team"}
	}
	var stateRef *linear.Ref
	if sid, ok := input["stateId"].(string); ok && sid != "" {
		if _, ok := s.states[sid]; !ok {
			return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: WorkflowState"}
		}
		stateRef = &linear.Ref{ID: sid}
	}
	var tbRef *linear.Ref
	if tbid, ok := input["targetBranchId"].(string); ok && tbid != "" {
		tbRef = &linear.Ref{ID: tbid}
	}
	now := s.nextTimeLocked()
	id := s.nextUUIDLocked('G')
	g := &linear.GitAutomationState{
		ID:           id,
		Event:        event,
		State:        stateRef,
		TargetBranch: tbRef,
		Team:         &linear.Ref{ID: teamID},
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	s.gitAutomations[id] = g
	cp := *g
	return &cp, nil
}

func (s *Server) updateGitAutomationStateLocked(id string, input map[string]any) (*linear.GitAutomationState, *fakeError) {
	g, ok := s.gitAutomations[id]
	if !ok || g.ArchivedAt != nil {
		return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: GitAutomationState"}
	}
	if v, ok := input["event"].(string); ok && v != "" {
		g.Event = v
	}
	if v, has := input["stateId"]; has {
		if v == nil || v == "" {
			g.State = nil
		} else if sid, ok := v.(string); ok {
			g.State = &linear.Ref{ID: sid}
		}
	}
	if v, has := input["targetBranchId"]; has {
		if v == nil || v == "" {
			g.TargetBranch = nil
		} else if tbid, ok := v.(string); ok {
			g.TargetBranch = &linear.Ref{ID: tbid}
		}
	}
	g.UpdatedAt = s.nextTimeLocked()
	cp := *g
	return &cp, nil
}

func (s *Server) createWebhookLocked(input map[string]any) (*linear.Webhook, *fakeError) {
	urlStr, _ := input["url"].(string)
	if strings.TrimSpace(urlStr) == "" {
		return nil, &fakeError{code: "BAD_USER_INPUT", message: "url is required"}
	}
	allPublic, _ := input["allPublicTeams"].(bool)
	teamID, _ := input["teamId"].(string)
	var teamRef *linear.Ref
	if teamID != "" {
		if _, ok := s.teams[teamID]; !ok {
			return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: Team"}
		}
		teamRef = &linear.Ref{ID: teamID}
	}
	enabled := true
	if v, ok := input["enabled"].(bool); ok {
		enabled = v
	}
	var resTypes []string
	if rawList, ok := input["resourceTypes"].([]any); ok {
		for _, item := range rawList {
			if str, ok := item.(string); ok {
				resTypes = append(resTypes, str)
			}
		}
	}
	secret := "lin_wh_fake_secret"
	if v, ok := input["secret"].(string); ok && v != "" {
		secret = v
	}
	now := s.nextTimeLocked()
	id := s.nextUUIDLocked('W')
	wh := &linear.Webhook{
		ID:             id,
		URL:            &urlStr,
		Label:          strPtrOrNil(input, "label"),
		Enabled:        enabled,
		AllPublicTeams: allPublic,
		ResourceTypes:  resTypes,
		Secret:         &secret,
		Team:           teamRef,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	s.webhooks[id] = wh
	cp := *wh
	return &cp, nil
}

func (s *Server) updateWebhookLocked(id string, input map[string]any) (*linear.Webhook, *fakeError) {
	wh, ok := s.webhooks[id]
	if !ok || wh.ArchivedAt != nil {
		return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: Webhook"}
	}
	if v, ok := input["url"].(string); ok && v != "" {
		wh.URL = &v
	}
	if _, has := input["label"]; has {
		wh.Label = strPtrOrNil(input, "label")
	}
	if v, ok := input["enabled"].(bool); ok {
		wh.Enabled = v
	}
	if rawList, ok := input["resourceTypes"].([]any); ok {
		var resTypes []string
		for _, item := range rawList {
			if str, ok := item.(string); ok {
				resTypes = append(resTypes, str)
			}
		}
		wh.ResourceTypes = resTypes
	}
	if v, ok := input["secret"].(string); ok && v != "" {
		wh.Secret = &v
	}
	wh.UpdatedAt = s.nextTimeLocked()
	cp := *wh
	return &cp, nil
}

// SetTemplateLastRecurredAtExternal mutates schedule.lastRecurredAt on a stored fake template
// to simulate Linear's recurring-issue scheduler running out of band.
func (s *Server) SetTemplateLastRecurredAtExternal(id, lastRecurredAt string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tpl, ok := s.templates[id]
	if !ok || tpl.ArchivedAt != nil {
		return fmt.Errorf("template %q not found", id)
	}
	data, err := decodeTemplateDataMap(tpl.TemplateData)
	if err != nil {
		return err
	}
	sched, ok := data["schedule"].(map[string]any)
	if !ok {
		sched = map[string]any{}
		data["schedule"] = sched
	}
	sched["lastRecurredAt"] = lastRecurredAt
	tdRaw, ferr := encodeTemplateDataAsLinearWire(data)
	if ferr != nil {
		return fmt.Errorf("%s", ferr.message)
	}
	tpl.TemplateData = tdRaw
	tpl.UpdatedAt = s.nextTimeLocked()
	return nil
}

// GetTemplateDataMap decodes and returns a fake template's stored templateData JSON object.
func (s *Server) GetTemplateDataMap(id string) (map[string]any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	tpl, ok := s.templates[id]
	if !ok {
		return nil, fmt.Errorf("template %q not found", id)
	}
	return decodeTemplateDataMap(tpl.TemplateData)
}

func decodeTemplateDataMap(raw json.RawMessage) (map[string]any, error) {
	var asString string
	if err := json.Unmarshal(raw, &asString); err == nil {
		var m map[string]any
		if err := json.Unmarshal([]byte(asString), &m); err != nil {
			return nil, err
		}
		return m, nil
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, err
	}
	return m, nil
}

func encodeTemplateDataAsLinearWire(v any) (json.RawMessage, *fakeError) {
	// Real Linear GraphQL returns templateData as a JSON string inside JSON!
	rawBytes, err := json.Marshal(v)
	if err != nil {
		return nil, &fakeError{code: "BAD_USER_INPUT", message: fmt.Sprintf("invalid templateData: %v", err)}
	}
	quoted, err := json.Marshal(string(rawBytes))
	if err != nil {
		return nil, &fakeError{code: "BAD_USER_INPUT", message: fmt.Sprintf("invalid templateData string: %v", err)}
	}
	return json.RawMessage(quoted), nil
}

func (s *Server) createTemplateLocked(input map[string]any) (*linear.Template, *fakeError) {
	name, _ := input["name"].(string)
	tplType, _ := input["type"].(string)
	if strings.TrimSpace(name) == "" || strings.TrimSpace(tplType) == "" {
		return nil, &fakeError{code: "BAD_USER_INPUT", message: "name and type are required"}
	}
	var teamRef *linear.Ref
	if teamID, ok := input["teamId"].(string); ok && teamID != "" {
		if _, ok := s.teams[teamID]; !ok {
			return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: Team"}
		}
		teamRef = &linear.Ref{ID: teamID}
	}
	tdRaw, ferr := encodeTemplateDataAsLinearWire(input["templateData"])
	if ferr != nil {
		return nil, ferr
	}
	sortOrder := 0.0
	if so, ok := asFloat(input["sortOrder"]); ok {
		sortOrder = so
	}
	now := s.nextTimeLocked()
	id := s.nextUUIDLocked('P')
	tpl := &linear.Template{
		ID:           id,
		Name:         name,
		Type:         tplType,
		Description:  strPtrOrNil(input, "description"),
		Icon:         strPtrOrNil(input, "icon"),
		Color:        strPtrOrNil(input, "color"),
		SortOrder:    sortOrder,
		TemplateData: tdRaw,
		Team:         teamRef,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	s.templates[id] = tpl
	cp := *tpl
	return &cp, nil
}

func (s *Server) updateTemplateLocked(id string, input map[string]any) (*linear.Template, *fakeError) {
	tpl, ok := s.templates[id]
	if !ok || tpl.ArchivedAt != nil {
		return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: Template"}
	}
	if v, ok := input["name"].(string); ok && v != "" {
		tpl.Name = v
	}
	if _, has := input["description"]; has {
		tpl.Description = strPtrOrNil(input, "description")
	}
	if _, has := input["icon"]; has {
		tpl.Icon = strPtrOrNil(input, "icon")
	}
	if _, has := input["color"]; has {
		tpl.Color = strPtrOrNil(input, "color")
	}
	if v, ok := asFloat(input["sortOrder"]); ok {
		tpl.SortOrder = v
	}
	if v, has := input["teamId"]; has {
		if v == nil || v == "" {
			tpl.Team = nil
		} else if tid, ok := v.(string); ok {
			tpl.Team = &linear.Ref{ID: tid}
		}
	}
	if v, has := input["templateData"]; has {
		tdRaw, ferr := encodeTemplateDataAsLinearWire(v)
		if ferr != nil {
			return nil, ferr
		}
		tpl.TemplateData = tdRaw
	}
	tpl.UpdatedAt = s.nextTimeLocked()
	cp := *tpl
	return &cp, nil
}

func (s *Server) createProjectStatusLocked(input map[string]any) (*linear.ProjectStatus, *fakeError) {
	name, _ := input["name"].(string)
	stype, _ := input["type"].(string)
	color, _ := input["color"].(string)
	pos, _ := asFloat(input["position"])
	indefinite, _ := input["indefinite"].(bool)
	var teamRef *linear.Ref
	if teamID, ok := input["teamId"].(string); ok && teamID != "" {
		if _, ok := s.teams[teamID]; !ok {
			return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: Team"}
		}
		teamRef = &linear.Ref{ID: teamID}
	}
	now := s.nextTimeLocked()
	id := s.nextUUIDLocked('J')
	ps := &linear.ProjectStatus{
		ID:          id,
		Name:        name,
		Type:        stype,
		Color:       color,
		Description: strPtrOrNil(input, "description"),
		Indefinite:  indefinite,
		Position:    pos,
		Team:        teamRef,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	s.projectStatuses[id] = ps
	cp := *ps
	return &cp, nil
}

func (s *Server) updateProjectStatusLocked(id string, input map[string]any) (*linear.ProjectStatus, *fakeError) {
	ps, ok := s.projectStatuses[id]
	if !ok || ps.ArchivedAt != nil {
		return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: ProjectStatus"}
	}
	if v, ok := input["name"].(string); ok && v != "" {
		ps.Name = v
	}
	if v, ok := input["type"].(string); ok && v != "" {
		ps.Type = v
	}
	if v, ok := input["color"].(string); ok && v != "" {
		ps.Color = v
	}
	if _, has := input["description"]; has {
		ps.Description = strPtrOrNil(input, "description")
	}
	if v, ok := input["indefinite"].(bool); ok {
		ps.Indefinite = v
	}
	if v, ok := asFloat(input["position"]); ok {
		ps.Position = v
	}
	ps.UpdatedAt = s.nextTimeLocked()
	cp := *ps
	return &cp, nil
}

func (s *Server) createCustomerStatusLocked(input map[string]any) (*linear.CustomerStatus, *fakeError) {
	name, _ := input["name"].(string)
	displayName, _ := input["displayName"].(string)
	if displayName == "" {
		displayName = name
	}
	if name == "" {
		name = displayName
	}
	color, _ := input["color"].(string)
	if color == "" {
		color = "#5E6AD2"
	}
	pos, _ := asFloat(input["position"])
	now := s.nextTimeLocked()
	id := s.nextUUIDLocked('C')
	cs := &linear.CustomerStatus{
		ID:          id,
		Name:        name,
		DisplayName: displayName,
		Color:       color,
		Description: strPtrOrNil(input, "description"),
		Position:    pos,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	s.customerStatuses[id] = cs
	cp := *cs
	return &cp, nil
}

func (s *Server) updateCustomerStatusLocked(id string, input map[string]any) (*linear.CustomerStatus, *fakeError) {
	cs, ok := s.customerStatuses[id]
	if !ok || cs.ArchivedAt != nil {
		return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: CustomerStatus"}
	}
	if v, ok := input["name"].(string); ok && v != "" {
		cs.Name = v
	}
	if v, ok := input["displayName"].(string); ok && v != "" {
		cs.DisplayName = v
	}
	if v, ok := input["color"].(string); ok && v != "" {
		cs.Color = v
	}
	if _, has := input["description"]; has {
		cs.Description = strPtrOrNil(input, "description")
	}
	if v, ok := asFloat(input["position"]); ok {
		cs.Position = v
	}
	cs.UpdatedAt = s.nextTimeLocked()
	cp := *cs
	return &cp, nil
}

func (s *Server) createCustomerTierLocked(input map[string]any) (*linear.CustomerTier, *fakeError) {
	name, _ := input["name"].(string)
	displayName, _ := input["displayName"].(string)
	if displayName == "" {
		displayName = name
	}
	if name == "" {
		name = displayName
	}
	color, _ := input["color"].(string)
	if color == "" {
		color = "#8A8F98"
	}
	pos, _ := asFloat(input["position"])
	now := s.nextTimeLocked()
	id := s.nextUUIDLocked('R')
	ct := &linear.CustomerTier{
		ID:          id,
		Name:        name,
		DisplayName: displayName,
		Color:       color,
		Description: strPtrOrNil(input, "description"),
		Position:    pos,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	s.customerTiers[id] = ct
	cp := *ct
	return &cp, nil
}

func (s *Server) updateCustomerTierLocked(id string, input map[string]any) (*linear.CustomerTier, *fakeError) {
	ct, ok := s.customerTiers[id]
	if !ok || ct.ArchivedAt != nil {
		return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: CustomerTier"}
	}
	if v, ok := input["name"].(string); ok && v != "" {
		ct.Name = v
	}
	if v, ok := input["displayName"].(string); ok && v != "" {
		ct.DisplayName = v
	}
	if v, ok := input["color"].(string); ok && v != "" {
		ct.Color = v
	}
	if _, has := input["description"]; has {
		ct.Description = strPtrOrNil(input, "description")
	}
	if v, ok := asFloat(input["position"]); ok {
		ct.Position = v
	}
	ct.UpdatedAt = s.nextTimeLocked()
	cp := *ct
	return &cp, nil
}
