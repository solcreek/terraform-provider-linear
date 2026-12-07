package linear

import "encoding/json"

// Ref represents a minimal GraphQL relation reference with an ID.
type Ref struct {
	ID string `json:"id"`
}

// PageInfo mirrors Linear's Relay-style pagination metadata.
type PageInfo struct {
	HasNextPage bool    `json:"hasNextPage"`
	EndCursor   *string `json:"endCursor"`
}

// Organization represents a Linear workspace.
type Organization struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	URLKey      string  `json:"urlKey"`
	LogoURL     *string `json:"logoUrl"`
	SAMLEnabled bool    `json:"samlEnabled"`
	SCIMEnabled bool    `json:"scimEnabled"`
	CreatedAt   string  `json:"createdAt"`
	UpdatedAt   string  `json:"updatedAt"`
}

// TeamSecuritySettings represents role-based security restrictions on a team.
type TeamSecuritySettings struct {
	AgentSkillsManagement *string `json:"agentSkillsManagement,omitempty"`
	AutomationManagement  *string `json:"automationManagement,omitempty"`
	IssueSharing          *string `json:"issueSharing,omitempty"`
	LabelManagement       *string `json:"labelManagement,omitempty"`
	MemberManagement      *string `json:"memberManagement,omitempty"`
	PinnedViewManagement  *string `json:"pinnedViewManagement,omitempty"`
	TeamManagement        *string `json:"teamManagement,omitempty"`
	TemplateManagement    *string `json:"templateManagement,omitempty"`
}

// Team represents a Linear team returned by the GraphQL API.
type Team struct {
	ID                             string                `json:"id"`
	Key                            string                `json:"key"`
	Name                           string                `json:"name"`
	Description                    *string               `json:"description"`
	Icon                           *string               `json:"icon"`
	Color                          *string               `json:"color"`
	Timezone                       string                `json:"timezone"`
	Private                        bool                  `json:"private"`
	Visibility                     string                `json:"visibility"`
	Parent                         *Ref                  `json:"parent"`
	AutoArchivePeriod              float64               `json:"autoArchivePeriod"`
	AutoClosePeriod                *float64              `json:"autoClosePeriod"`
	AutoCloseStateID               *string               `json:"autoCloseStateId"`
	AutoCloseChildIssues           *bool                 `json:"autoCloseChildIssues"`
	AutoCloseParentIssues          *bool                 `json:"autoCloseParentIssues"`
	CyclesEnabled                  bool                  `json:"cyclesEnabled"`
	CycleDuration                  float64               `json:"cycleDuration"`
	CycleCooldownTime              float64               `json:"cycleCooldownTime"`
	CycleStartDay                  float64               `json:"cycleStartDay"`
	CycleLockToActive              bool                  `json:"cycleLockToActive"`
	CycleIssueAutoAssignStarted    bool                  `json:"cycleIssueAutoAssignStarted"`
	CycleIssueAutoAssignCompleted  bool                  `json:"cycleIssueAutoAssignCompleted"`
	UpcomingCycleCount             float64               `json:"upcomingCycleCount"`
	TriageEnabled                  bool                  `json:"triageEnabled"`
	RequirePriorityToLeaveTriage   bool                  `json:"requirePriorityToLeaveTriage"`
	DefaultIssueEstimate           float64               `json:"defaultIssueEstimate"`
	IssueEstimationType            string                `json:"issueEstimationType"`
	IssueEstimationAllowZero       bool                  `json:"issueEstimationAllowZero"`
	IssueEstimationExtended        bool                  `json:"issueEstimationExtended"`
	GroupIssueHistory              bool                  `json:"groupIssueHistory"`
	SetIssueSortOrderOnStateChange string                `json:"setIssueSortOrderOnStateChange"`
	InitiativesEnabled             bool                  `json:"initiativesEnabled"`
	InheritWorkflowStatuses        bool                  `json:"inheritWorkflowStatuses"`
	InheritIssueEstimation         bool                  `json:"inheritIssueEstimation"`
	AIDiscussionSummariesEnabled   bool                  `json:"aiDiscussionSummariesEnabled"`
	AIThreadSummariesEnabled       bool                  `json:"aiThreadSummariesEnabled"`
	AllMembersCanJoin              *bool                 `json:"allMembersCanJoin"`
	JoinByDefault                  *bool                 `json:"joinByDefault"`
	DefaultIssueState              *Ref                  `json:"defaultIssueState"`
	DefaultProjectTemplate         *Ref                  `json:"defaultProjectTemplate"`
	DefaultTemplateForMembers      *Ref                  `json:"defaultTemplateForMembers"`
	DefaultTemplateForNonMembers   *Ref                  `json:"defaultTemplateForNonMembers"`
	SecuritySettings               *TeamSecuritySettings `json:"securitySettings"`
	ArchivedAt                     *string               `json:"archivedAt"`
	RetiredAt                      *string               `json:"retiredAt"`
	CreatedAt                      string                `json:"createdAt"`
	UpdatedAt                      string                `json:"updatedAt"`
}

// WorkflowState represents a Linear workflow state.
type WorkflowState struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	Type          string  `json:"type"`
	Color         string  `json:"color"`
	Description   *string `json:"description"`
	Position      float64 `json:"position"`
	Team          *Ref    `json:"team"`
	InheritedFrom *Ref    `json:"inheritedFrom"`
	ArchivedAt    *string `json:"archivedAt"`
	CreatedAt     string  `json:"createdAt"`
	UpdatedAt     string  `json:"updatedAt"`
}

// IssueLabel represents a Linear workspace or team label.
type IssueLabel struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Color       string  `json:"color"`
	Description *string `json:"description"`
	IsGroup     bool    `json:"isGroup"`
	GroupType   *string `json:"groupType"`
	Parent      *Ref    `json:"parent"`
	Team        *Ref    `json:"team"`
	ArchivedAt  *string `json:"archivedAt"`
	RetiredAt   *string `json:"retiredAt"`
	CreatedAt   string  `json:"createdAt"`
	UpdatedAt   string  `json:"updatedAt"`
}

// UserRef represents a minimal user reference including email.
type UserRef struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}

// User represents a Linear workspace user.
type User struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	DisplayName string  `json:"displayName"`
	Email       string  `json:"email"`
	Active      bool    `json:"active"`
	Admin       bool    `json:"admin"`
	Guest       bool    `json:"guest"`
	App         bool    `json:"app"`
	ArchivedAt  *string `json:"archivedAt"`
	CreatedAt   string  `json:"createdAt"`
	UpdatedAt   string  `json:"updatedAt"`
}

// TeamMembership represents a user's membership in a Linear team.
type TeamMembership struct {
	ID         string   `json:"id"`
	Owner      bool     `json:"owner"`
	SortOrder  float64  `json:"sortOrder"`
	Team       *Ref     `json:"team"`
	User       *UserRef `json:"user"`
	ArchivedAt *string  `json:"archivedAt"`
	CreatedAt  string   `json:"createdAt"`
	UpdatedAt  string   `json:"updatedAt"`
}

// GitAutomationState represents a git event -> workflow state automation rule on a team.
type GitAutomationState struct {
	ID           string  `json:"id"`
	Event        string  `json:"event"`
	State        *Ref    `json:"state"`
	TargetBranch *Ref    `json:"targetBranch"`
	Team         *Ref    `json:"team"`
	ArchivedAt   *string `json:"archivedAt"`
	CreatedAt    string  `json:"createdAt"`
	UpdatedAt    string  `json:"updatedAt"`
}

// Webhook represents a Linear outbound HTTP webhook.
type Webhook struct {
	ID             string   `json:"id"`
	URL            *string  `json:"url"`
	Label          *string  `json:"label"`
	Enabled        bool     `json:"enabled"`
	AllPublicTeams bool     `json:"allPublicTeams"`
	ResourceTypes  []string `json:"resourceTypes"`
	Secret         *string  `json:"secret"`
	Team           *Ref     `json:"team"`
	ArchivedAt     *string  `json:"archivedAt"`
	CreatedAt      string   `json:"createdAt"`
	UpdatedAt      string   `json:"updatedAt"`
}

// Template represents a Linear issue, project, document, or release-note template.
type Template struct {
	ID           string          `json:"id"`
	Name         string          `json:"name"`
	Type         string          `json:"type"`
	Description  *string         `json:"description"`
	Icon         *string         `json:"icon"`
	Color        *string         `json:"color"`
	SortOrder    float64         `json:"sortOrder"`
	TemplateData json.RawMessage `json:"templateData"`
	Team         *Ref            `json:"team"`
	ArchivedAt   *string         `json:"archivedAt"`
	CreatedAt    string          `json:"createdAt"`
	UpdatedAt    string          `json:"updatedAt"`
}

// ProjectStatus represents a Linear project status.
type ProjectStatus struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Type        string  `json:"type"`
	Color       string  `json:"color"`
	Description *string `json:"description"`
	Indefinite  bool    `json:"indefinite"`
	Position    float64 `json:"position"`
	Team        *Ref    `json:"team"`
	ArchivedAt  *string `json:"archivedAt"`
	CreatedAt   string  `json:"createdAt"`
	UpdatedAt   string  `json:"updatedAt"`
}

// CustomerStatus represents a Linear customer lifecycle status.
type CustomerStatus struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	DisplayName string  `json:"displayName"`
	Color       string  `json:"color"`
	Description *string `json:"description"`
	Position    float64 `json:"position"`
	ArchivedAt  *string `json:"archivedAt"`
	CreatedAt   string  `json:"createdAt"`
	UpdatedAt   string  `json:"updatedAt"`
}

// CustomerTier represents a Linear customer tier.
type CustomerTier struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	DisplayName string  `json:"displayName"`
	Color       string  `json:"color"`
	Description *string `json:"description"`
	Position    float64 `json:"position"`
	ArchivedAt  *string `json:"archivedAt"`
	CreatedAt   string  `json:"createdAt"`
	UpdatedAt   string  `json:"updatedAt"`
}
