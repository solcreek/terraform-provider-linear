package linear

const teamFields = `
  id
  key
  name
  description
  icon
  color
  timezone
  private
  visibility
  parent { id }
  autoArchivePeriod
  autoClosePeriod
  autoCloseStateId
  autoCloseChildIssues
  autoCloseParentIssues
  cyclesEnabled
  cycleDuration
  cycleCooldownTime
  cycleStartDay
  cycleLockToActive
  cycleIssueAutoAssignStarted
  cycleIssueAutoAssignCompleted
  upcomingCycleCount
  triageEnabled
  requirePriorityToLeaveTriage
  defaultIssueEstimate
  issueEstimationType
  issueEstimationAllowZero
  issueEstimationExtended
  groupIssueHistory
  setIssueSortOrderOnStateChange
  initiativesEnabled
  inheritWorkflowStatuses
  inheritIssueEstimation
  aiDiscussionSummariesEnabled
  aiThreadSummariesEnabled
  allMembersCanJoin
  joinByDefault
  defaultIssueState { id }
  defaultProjectTemplate { id }
  defaultTemplateForMembers { id }
  defaultTemplateForNonMembers { id }
  securitySettings
  archivedAt
  retiredAt
  createdAt
  updatedAt
`

const workflowStateFields = `
  id
  name
  type
  color
  description
  position
  team { id }
  inheritedFrom { id }
  archivedAt
  createdAt
  updatedAt
`

const issueLabelFields = `
  id
  name
  color
  description
  isGroup
  groupType
  parent { id }
  team { id }
  archivedAt
  retiredAt
  createdAt
  updatedAt
`

const (
	QueryOrganization = `
query Organization {
  organization {
    id
    name
    urlKey
    logoUrl
    samlEnabled
    scimEnabled
    createdAt
    updatedAt
  }
}`

	QueryTeam = `
query Team($id: String!) {
  team(id: $id) {` + teamFields + `  }
}`

	QueryTeamsByKey = `
query TeamsByKey($key: String!) {
  teams(filter: { key: { eq: $key } }, first: 10) {
    nodes {` + teamFields + `    }
  }
}`

	QueryTeams = `
query Teams($first: Int, $after: String) {
  teams(first: $first, after: $after) {
    nodes {` + teamFields + `    }
    pageInfo {
      hasNextPage
      endCursor
    }
  }
}`

	QueryWorkflowState = `
query WorkflowState($id: String!) {
  workflowState(id: $id) {` + workflowStateFields + `  }
}`

	QueryWorkflowStates = `
query WorkflowStates($filter: WorkflowStateFilter, $first: Int, $after: String) {
  workflowStates(filter: $filter, first: $first, after: $after) {
    nodes {` + workflowStateFields + `    }
    pageInfo {
      hasNextPage
      endCursor
    }
  }
}`

	QueryIssueLabel = `
query IssueLabel($id: String!) {
  issueLabel(id: $id) {` + issueLabelFields + `  }
}`

	QueryIssueLabels = `
query IssueLabels($filter: IssueLabelFilter, $first: Int, $after: String) {
  issueLabels(filter: $filter, first: $first, after: $after) {
    nodes {` + issueLabelFields + `    }
    pageInfo {
      hasNextPage
      endCursor
    }
  }
}`

	MutationTeamCreate = `
mutation TeamCreate($input: TeamCreateInput!, $copySettingsFromTeamId: String) {
  teamCreate(input: $input, copySettingsFromTeamId: $copySettingsFromTeamId) {
    success
    team {` + teamFields + `    }
  }
}`

	MutationTeamUpdate = `
mutation TeamUpdate($id: String!, $input: TeamUpdateInput!) {
  teamUpdate(id: $id, input: $input) {
    success
    team {` + teamFields + `    }
  }
}`

	MutationTeamDelete = `
mutation TeamDelete($id: String!) {
  teamDelete(id: $id) {
    success
    entityId
  }
}`

	MutationWorkflowStateCreate = `
mutation WorkflowStateCreate($input: WorkflowStateCreateInput!) {
  workflowStateCreate(input: $input) {
    success
    workflowState {` + workflowStateFields + `    }
  }
}`

	MutationWorkflowStateUpdate = `
mutation WorkflowStateUpdate($id: String!, $input: WorkflowStateUpdateInput!) {
  workflowStateUpdate(id: $id, input: $input) {
    success
    workflowState {` + workflowStateFields + `    }
  }
}`

	MutationWorkflowStateArchive = `
mutation WorkflowStateArchive($id: String!) {
  workflowStateArchive(id: $id) {
    success
    entity {
      id
      archivedAt
    }
  }
}`

	MutationIssueLabelCreate = `
mutation IssueLabelCreate($input: IssueLabelCreateInput!, $replaceTeamLabels: Boolean) {
  issueLabelCreate(input: $input, replaceTeamLabels: $replaceTeamLabels) {
    success
    issueLabel {` + issueLabelFields + `    }
  }
}`

	MutationIssueLabelUpdate = `
mutation IssueLabelUpdate($id: String!, $input: IssueLabelUpdateInput!, $replaceTeamLabels: Boolean) {
  issueLabelUpdate(id: $id, input: $input, replaceTeamLabels: $replaceTeamLabels) {
    success
    issueLabel {` + issueLabelFields + `    }
  }
}`

	MutationIssueLabelDelete = `
mutation IssueLabelDelete($id: String!) {
  issueLabelDelete(id: $id) {
    success
    entityId
  }
}`

	MutationIssueLabelRetire = `
mutation IssueLabelRetire($id: String!) {
  issueLabelRetire(id: $id) {
    success
    issueLabel {` + issueLabelFields + `    }
  }
}`

	MutationIssueLabelRestore = `
mutation IssueLabelRestore($id: String!) {
  issueLabelRestore(id: $id) {
    success
    issueLabel {` + issueLabelFields + `    }
  }
}`
)

// AllDocuments maps every GraphQL operation name to its document for schema validation tests.
var AllDocuments = map[string]string{
	"QueryOrganization":            QueryOrganization,
	"QueryTeam":                    QueryTeam,
	"QueryTeamsByKey":              QueryTeamsByKey,
	"QueryTeams":                   QueryTeams,
	"QueryWorkflowState":           QueryWorkflowState,
	"QueryWorkflowStates":          QueryWorkflowStates,
	"QueryIssueLabel":              QueryIssueLabel,
	"QueryIssueLabels":             QueryIssueLabels,
	"MutationTeamCreate":           MutationTeamCreate,
	"MutationTeamUpdate":           MutationTeamUpdate,
	"MutationTeamDelete":           MutationTeamDelete,
	"MutationWorkflowStateCreate":  MutationWorkflowStateCreate,
	"MutationWorkflowStateUpdate":  MutationWorkflowStateUpdate,
	"MutationWorkflowStateArchive": MutationWorkflowStateArchive,
	"MutationIssueLabelCreate":     MutationIssueLabelCreate,
	"MutationIssueLabelUpdate":     MutationIssueLabelUpdate,
	"MutationIssueLabelDelete":     MutationIssueLabelDelete,
	"MutationIssueLabelRetire":     MutationIssueLabelRetire,
	"MutationIssueLabelRestore":    MutationIssueLabelRestore,
}
