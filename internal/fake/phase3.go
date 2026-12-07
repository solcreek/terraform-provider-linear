package fake

import (
	"encoding/json"
	"sort"
	"strings"

	"github.com/solcreek/terraform-provider-linear/internal/linear"
)

func (s *Server) dispatchPhase3Locked(query string, vars map[string]any) (any, *fakeError, bool) {
	switch {
	case strings.Contains(query, "mutation OrganizationUpdate("):
		input, _ := vars["input"].(map[string]any)
		s.applyOrganizationUpdateLocked(input)
		cp := s.org
		return map[string]any{
			"organizationUpdate": map[string]any{
				"success":      true,
				"organization": cp,
			},
		}, nil, true

	case strings.Contains(query, "query CustomView("):
		id, _ := vars["id"].(string)
		cv, ok := s.customViews[id]
		if !ok {
			return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: CustomView"}, true
		}
		cp := *cv
		return map[string]any{"customView": &cp}, nil, true

	case strings.Contains(query, "query CustomViews("):
		var items []linear.CustomView
		for _, cv := range s.customViews {
			if cv.ArchivedAt == nil {
				items = append(items, *cv)
			}
		}
		sort.Slice(items, func(i, j int) bool { return items[i].ID < items[j].ID })
		page, pageInfo := paginate(items, vars)
		return map[string]any{
			"customViews": map[string]any{
				"nodes":    page,
				"pageInfo": pageInfo,
			},
		}, nil, true

	case strings.Contains(query, "mutation CustomViewCreate("):
		input, _ := vars["input"].(map[string]any)
		cv, ferr := s.createCustomViewLocked(input)
		return map[string]any{
			"customViewCreate": map[string]any{
				"success":    ferr == nil,
				"customView": cv,
			},
		}, ferr, true

	case strings.Contains(query, "mutation CustomViewUpdate("):
		id, _ := vars["id"].(string)
		input, _ := vars["input"].(map[string]any)
		cv, ferr := s.updateCustomViewLocked(id, input)
		return map[string]any{
			"customViewUpdate": map[string]any{
				"success":    ferr == nil,
				"customView": cv,
			},
		}, ferr, true

	case strings.Contains(query, "mutation CustomViewDelete("):
		id, _ := vars["id"].(string)
		if _, ok := s.customViews[id]; !ok {
			return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: CustomView"}, true
		}
		delete(s.customViews, id)
		return map[string]any{
			"customViewDelete": map[string]any{
				"success":  true,
				"entityId": id,
			},
		}, nil, true
	}
	return nil, nil, false
}

func (s *Server) applyOrganizationUpdateLocked(input map[string]any) {
	if v, ok := input["name"].(string); ok && v != "" {
		s.org.Name = v
	}
	if v, ok := input["urlKey"].(string); ok && v != "" {
		s.org.URLKey = v
	}
	if _, has := input["logoUrl"]; has {
		s.org.LogoURL = strPtrOrNil(input, "logoUrl")
	}
	if _, has := input["gitBranchFormat"]; has {
		s.org.GitBranchFormat = strPtrOrNil(input, "gitBranchFormat")
	}
	if v, ok := input["gitLinkbackMessagesEnabled"].(bool); ok {
		s.org.GitLinkbackMessagesEnabled = v
	}
	if v, ok := input["gitPublicLinkbackMessagesEnabled"].(bool); ok {
		s.org.GitPublicLinkbackMessagesEnabled = v
	}
	if v, ok := input["gitLinkbackDescriptionsEnabled"].(bool); ok {
		s.org.GitLinkbackDescriptionsEnabled = v
	}
	if v, ok := input["suggestedBranchNameEnabled"].(bool); ok {
		s.org.SuggestedBranchNameEnabled = v
	}
	if v, ok := input["pullRequestIssueMode"].(string); ok && v != "" {
		s.org.PullRequestIssueMode = v
	}
	if v, ok := input["pullRequestTourEnabled"].(bool); ok {
		s.org.PullRequestTourEnabled = v
	}
	if v, ok := input["customersEnabled"].(bool); ok {
		s.org.CustomersEnabled = v
	}
	if v, ok := input["roadmapEnabled"].(bool); ok {
		s.org.RoadmapEnabled = v
	}
	if v, ok := input["feedEnabled"].(bool); ok {
		s.org.FeedEnabled = v
	}
	if v, ok := input["aiDiscussionSummariesEnabled"].(bool); ok {
		s.org.AIDiscussionSummariesEnabled = v
	}
	if v, ok := input["aiThreadSummariesEnabled"].(bool); ok {
		s.org.AIThreadSummariesEnabled = v
	}
	if v, ok := input["aiTelemetryEnabled"].(bool); ok {
		s.org.AITelemetryEnabled = v
	}
	if v, ok := input["generatedUpdatesEnabled"].(bool); ok {
		s.org.GeneratedUpdatesEnabled = v
	}
	if _, has := input["restrictAgentInvocationToMembers"]; has {
		if v, ok := input["restrictAgentInvocationToMembers"].(bool); ok {
			s.org.RestrictAgentInvocationToMembers = &v
		} else if input["restrictAgentInvocationToMembers"] == nil {
			s.org.RestrictAgentInvocationToMembers = nil
		}
	}
	if v, ok := asFloat(input["fiscalYearStartMonth"]); ok {
		s.org.FiscalYearStartMonth = v
	}
	if rawDays, ok := input["workingDays"].([]any); ok {
		days := make([]float64, 0, len(rawDays))
		for _, d := range rawDays {
			if f, ok := asFloat(d); ok {
				days = append(days, f)
			}
		}
		s.org.WorkingDays = days
	}
	if _, has := input["projectUpdateReminderFrequencyInWeeks"]; has {
		if v, ok := asFloat(input["projectUpdateReminderFrequencyInWeeks"]); ok {
			s.org.ProjectUpdateReminderFrequencyInWeeks = &v
		} else if input["projectUpdateReminderFrequencyInWeeks"] == nil {
			s.org.ProjectUpdateReminderFrequencyInWeeks = nil
		}
	}
	if v, ok := input["projectUpdateRemindersDay"].(string); ok && v != "" {
		s.org.ProjectUpdateRemindersDay = v
	}
	if v, ok := asFloat(input["projectUpdateRemindersHour"]); ok {
		s.org.ProjectUpdateRemindersHour = v
	}
	if _, has := input["initiativeUpdateReminderFrequencyInWeeks"]; has {
		if v, ok := asFloat(input["initiativeUpdateReminderFrequencyInWeeks"]); ok {
			s.org.InitiativeUpdateReminderFrequencyInWeeks = &v
		} else if input["initiativeUpdateReminderFrequencyInWeeks"] == nil {
			s.org.InitiativeUpdateReminderFrequencyInWeeks = nil
		}
	}
	if v, ok := input["initiativeUpdateRemindersDay"].(string); ok && v != "" {
		s.org.InitiativeUpdateRemindersDay = v
	}
	if v, ok := asFloat(input["initiativeUpdateRemindersHour"]); ok {
		s.org.InitiativeUpdateRemindersHour = v
	}
	if v, ok := input["slackAutoCreateProjectChannel"].(bool); ok {
		s.org.SlackAutoCreateProjectChannel = v
	}
	if v, ok := input["slackProjectChannelPrefix"].(string); ok {
		s.org.SlackProjectChannelPrefix = v
	}
	if v, ok := input["slackProjectChannelsEnabled"].(bool); ok {
		s.org.SlackProjectChannelsEnabled = v
	}
	s.org.UpdatedAt = s.nextTimeLocked()
}

func marshalRawOrDefault(v any, defaultJSON string) json.RawMessage {
	if v == nil {
		if defaultJSON == "" {
			return nil
		}
		return json.RawMessage(defaultJSON)
	}
	b, err := json.Marshal(v)
	if err != nil {
		return json.RawMessage(defaultJSON)
	}
	return json.RawMessage(b)
}

func (s *Server) createCustomViewLocked(input map[string]any) (*linear.CustomView, *fakeError) {
	name, _ := input["name"].(string)
	if strings.TrimSpace(name) == "" {
		return nil, &fakeError{code: "BAD_USER_INPUT", message: "custom view name is required"}
	}
	var teamRef *linear.Ref
	if tid, ok := input["teamId"].(string); ok && tid != "" {
		if _, ok := s.teams[tid]; !ok {
			return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: Team"}
		}
		teamRef = &linear.Ref{ID: tid}
	}
	ownerID := "22222222-2222-4222-8222-222222222221"
	if oid, ok := input["ownerId"].(string); ok && oid != "" {
		ownerID = oid
	}
	shared, _ := input["shared"].(bool)

	modelName := "Issue"
	if input["projectFilterData"] != nil {
		modelName = "Project"
	} else if input["initiativeFilterData"] != nil {
		modelName = "Initiative"
	} else if input["feedItemFilterData"] != nil {
		modelName = "FeedItem"
	}

	now := s.nextTimeLocked()
	id := s.nextUUIDLocked('V')
	cv := &linear.CustomView{
		ID:                   id,
		Name:                 name,
		Description:          strPtrOrNil(input, "description"),
		Icon:                 strPtrOrNil(input, "icon"),
		Color:                strPtrOrNil(input, "color"),
		Shared:               shared,
		ModelName:            modelName,
		SlugID:               strings.ReplaceAll(id[:12], "-", ""),
		FilterData:           marshalRawOrDefault(input["filterData"], "{}"),
		ProjectFilterData:    marshalRawOrDefault(input["projectFilterData"], ""),
		InitiativeFilterData: marshalRawOrDefault(input["initiativeFilterData"], ""),
		FeedItemFilterData:   marshalRawOrDefault(input["feedItemFilterData"], ""),
		Team:                 teamRef,
		Owner:                &linear.Ref{ID: ownerID},
		CreatedAt:            now,
		UpdatedAt:            now,
	}
	s.customViews[id] = cv
	cp := *cv
	return &cp, nil
}

func (s *Server) updateCustomViewLocked(id string, input map[string]any) (*linear.CustomView, *fakeError) {
	cv, ok := s.customViews[id]
	if !ok || cv.ArchivedAt != nil {
		return nil, &fakeError{code: "NOT_FOUND", message: "Entity not found: CustomView"}
	}
	if v, ok := input["name"].(string); ok && v != "" {
		cv.Name = v
	}
	if _, has := input["description"]; has {
		cv.Description = strPtrOrNil(input, "description")
	}
	if _, has := input["icon"]; has {
		cv.Icon = strPtrOrNil(input, "icon")
	}
	if _, has := input["color"]; has {
		cv.Color = strPtrOrNil(input, "color")
	}
	if v, ok := input["shared"].(bool); ok {
		cv.Shared = v
	}
	if v, has := input["teamId"]; has {
		if v == nil || v == "" {
			cv.Team = nil
		} else if tid, ok := v.(string); ok {
			cv.Team = &linear.Ref{ID: tid}
		}
	}
	if v, has := input["ownerId"]; has {
		if oid, ok := v.(string); ok && oid != "" {
			cv.Owner = &linear.Ref{ID: oid}
		}
	}
	if v, has := input["filterData"]; has {
		cv.FilterData = marshalRawOrDefault(v, "{}")
	}
	if v, has := input["projectFilterData"]; has {
		cv.ProjectFilterData = marshalRawOrDefault(v, "")
	}
	if v, has := input["initiativeFilterData"]; has {
		cv.InitiativeFilterData = marshalRawOrDefault(v, "")
	}
	if v, has := input["feedItemFilterData"]; has {
		cv.FeedItemFilterData = marshalRawOrDefault(v, "")
	}
	cv.UpdatedAt = s.nextTimeLocked()
	cp := *cv
	return &cp, nil
}
