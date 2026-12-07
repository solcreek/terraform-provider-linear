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

const userFields = `
  id
  name
  displayName
  email
  active
  admin
  guest
  app
  archivedAt
  createdAt
  updatedAt
`

const teamMembershipFields = `
  id
  owner
  sortOrder
  team { id }
  user {
    id
    email
  }
  archivedAt
  createdAt
  updatedAt
`

const gitAutomationStateFields = `
  id
  event
  state { id }
  targetBranch { id }
  team { id }
  archivedAt
  createdAt
  updatedAt
`

const webhookFields = `
  id
  url
  label
  enabled
  allPublicTeams
  resourceTypes
  secret
  team { id }
  archivedAt
  createdAt
  updatedAt
`

const templateFields = `
  id
  name
  type
  description
  icon
  color
  sortOrder
  templateData
  team { id }
  archivedAt
  createdAt
  updatedAt
`

const projectStatusFields = `
  id
  name
  type
  color
  description
  indefinite
  position
  team { id }
  archivedAt
  createdAt
  updatedAt
`

const customerStatusFields = `
  id
  name
  displayName
  color
  description
  position
  archivedAt
  createdAt
  updatedAt
`

const customerTierFields = `
  id
  name
  displayName
  color
  description
  position
  archivedAt
  createdAt
  updatedAt
`

const organizationFields = `
  id
  name
  urlKey
  logoUrl
  gitBranchFormat
  gitLinkbackMessagesEnabled
  gitPublicLinkbackMessagesEnabled
  gitLinkbackDescriptionsEnabled
  suggestedBranchNameEnabled
  pullRequestIssueMode
  pullRequestTourEnabled
  customersEnabled
  roadmapEnabled
  feedEnabled
  aiDiscussionSummariesEnabled
  aiThreadSummariesEnabled
  aiTelemetryEnabled
  generatedUpdatesEnabled
  restrictAgentInvocationToMembers
  fiscalYearStartMonth
  workingDays
  projectUpdateReminderFrequencyInWeeks
  projectUpdateRemindersDay
  projectUpdateRemindersHour
  initiativeUpdateReminderFrequencyInWeeks
  initiativeUpdateRemindersDay
  initiativeUpdateRemindersHour
  slackAutoCreateProjectChannel
  slackProjectChannelPrefix
  slackProjectChannelsEnabled
  samlEnabled
  scimEnabled
  createdAt
  updatedAt
`

const customViewFields = `
  id
  name
  description
  icon
  color
  shared
  modelName
  slugId
  filterData
  projectFilterData
  initiativeFilterData
  feedItemFilterData
  team { id }
  owner { id }
  archivedAt
  createdAt
  updatedAt
`

const (
	QueryOrganization = `
query Organization {
  organization {` + organizationFields + `  }
}`

	MutationOrganizationUpdate = `
mutation OrganizationUpdate($input: OrganizationUpdateInput!) {
  organizationUpdate(input: $input) {
    success
    organization {` + organizationFields + `    }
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

	QueryUser = `
query User($id: String!) {
  user(id: $id) {` + userFields + `  }
}`

	QueryUsers = `
query Users($filter: UserFilter, $includeDisabled: Boolean, $first: Int, $after: String) {
  users(filter: $filter, includeDisabled: $includeDisabled, first: $first, after: $after) {
    nodes {` + userFields + `    }
    pageInfo {
      hasNextPage
      endCursor
    }
  }
}`

	QueryTeamMembership = `
query TeamMembership($id: String!) {
  teamMembership(id: $id) {` + teamMembershipFields + `  }
}`

	QueryTeamMemberships = `
query TeamMemberships($first: Int, $after: String) {
  teamMemberships(first: $first, after: $after) {
    nodes {` + teamMembershipFields + `    }
    pageInfo {
      hasNextPage
      endCursor
    }
  }
}`

	MutationTeamMembershipCreate = `
mutation TeamMembershipCreate($input: TeamMembershipCreateInput!) {
  teamMembershipCreate(input: $input) {
    success
    teamMembership {` + teamMembershipFields + `    }
  }
}`

	MutationTeamMembershipUpdate = `
mutation TeamMembershipUpdate($id: String!, $input: TeamMembershipUpdateInput!) {
  teamMembershipUpdate(id: $id, input: $input) {
    success
    teamMembership {` + teamMembershipFields + `    }
  }
}`

	MutationTeamMembershipDelete = `
mutation TeamMembershipDelete($id: String!) {
  teamMembershipDelete(id: $id) {
    success
    entityId
  }
}`

	QueryTeamGitAutomationStates = `
query TeamGitAutomationStates($teamId: String!, $first: Int, $after: String) {
  team(id: $teamId) {
    id
    gitAutomationStates(first: $first, after: $after) {
      nodes {` + gitAutomationStateFields + `      }
      pageInfo {
        hasNextPage
        endCursor
      }
    }
  }
}`

	MutationGitAutomationStateCreate = `
mutation GitAutomationStateCreate($input: GitAutomationStateCreateInput!) {
  gitAutomationStateCreate(input: $input) {
    success
    gitAutomationState {` + gitAutomationStateFields + `    }
  }
}`

	MutationGitAutomationStateUpdate = `
mutation GitAutomationStateUpdate($id: String!, $input: GitAutomationStateUpdateInput!) {
  gitAutomationStateUpdate(id: $id, input: $input) {
    success
    gitAutomationState {` + gitAutomationStateFields + `    }
  }
}`

	MutationGitAutomationStateDelete = `
mutation GitAutomationStateDelete($id: String!) {
  gitAutomationStateDelete(id: $id) {
    success
    entityId
  }
}`

	QueryWebhook = `
query Webhook($id: String!) {
  webhook(id: $id) {` + webhookFields + `  }
}`

	QueryWebhooks = `
query Webhooks($first: Int, $after: String) {
  webhooks(first: $first, after: $after) {
    nodes {` + webhookFields + `    }
    pageInfo {
      hasNextPage
      endCursor
    }
  }
}`

	MutationWebhookCreate = `
mutation WebhookCreate($input: WebhookCreateInput!) {
  webhookCreate(input: $input) {
    success
    webhook {` + webhookFields + `    }
  }
}`

	MutationWebhookUpdate = `
mutation WebhookUpdate($id: String!, $input: WebhookUpdateInput!) {
  webhookUpdate(id: $id, input: $input) {
    success
    webhook {` + webhookFields + `    }
  }
}`

	MutationWebhookDelete = `
mutation WebhookDelete($id: String!) {
  webhookDelete(id: $id) {
    success
    entityId
  }
}`

	QueryTemplate = `
query Template($id: String!) {
  template(id: $id) {` + templateFields + `  }
}`

	QueryTemplates = `
query Templates {
  templates {` + templateFields + `  }
}`

	MutationTemplateCreate = `
mutation TemplateCreate($input: TemplateCreateInput!) {
  templateCreate(input: $input) {
    success
    template {` + templateFields + `    }
  }
}`

	MutationTemplateUpdate = `
mutation TemplateUpdate($id: String!, $input: TemplateUpdateInput!) {
  templateUpdate(id: $id, input: $input) {
    success
    template {` + templateFields + `    }
  }
}`

	MutationTemplateDelete = `
mutation TemplateDelete($id: String!) {
  templateDelete(id: $id) {
    success
    entityId
  }
}`

	QueryProjectStatus = `
query ProjectStatus($id: String!) {
  projectStatus(id: $id) {` + projectStatusFields + `  }
}`

	QueryProjectStatuses = `
query ProjectStatuses($first: Int, $after: String) {
  projectStatuses(first: $first, after: $after) {
    nodes {` + projectStatusFields + `    }
    pageInfo {
      hasNextPage
      endCursor
    }
  }
}`

	MutationProjectStatusCreate = `
mutation ProjectStatusCreate($input: ProjectStatusCreateInput!) {
  projectStatusCreate(input: $input) {
    success
    status {` + projectStatusFields + `    }
  }
}`

	MutationProjectStatusUpdate = `
mutation ProjectStatusUpdate($id: String!, $input: ProjectStatusUpdateInput!) {
  projectStatusUpdate(id: $id, input: $input) {
    success
    status {` + projectStatusFields + `    }
  }
}`

	MutationProjectStatusArchive = `
mutation ProjectStatusArchive($id: String!) {
  projectStatusArchive(id: $id) {
    success
    entity {
      id
      archivedAt
    }
  }
}`

	QueryCustomerStatus = `
query CustomerStatus($id: String!) {
  customerStatus(id: $id) {` + customerStatusFields + `  }
}`

	QueryCustomerStatuses = `
query CustomerStatuses($first: Int, $after: String) {
  customerStatuses(first: $first, after: $after) {
    nodes {` + customerStatusFields + `    }
    pageInfo {
      hasNextPage
      endCursor
    }
  }
}`

	MutationCustomerStatusCreate = `
mutation CustomerStatusCreate($input: CustomerStatusCreateInput!) {
  customerStatusCreate(input: $input) {
    success
    status {` + customerStatusFields + `    }
  }
}`

	MutationCustomerStatusUpdate = `
mutation CustomerStatusUpdate($id: String!, $input: CustomerStatusUpdateInput!) {
  customerStatusUpdate(id: $id, input: $input) {
    success
    status {` + customerStatusFields + `    }
  }
}`

	MutationCustomerStatusDelete = `
mutation CustomerStatusDelete($id: String!) {
  customerStatusDelete(id: $id) {
    success
    entityId
  }
}`

	QueryCustomerTier = `
query CustomerTier($id: String!) {
  customerTier(id: $id) {` + customerTierFields + `  }
}`

	QueryCustomerTiers = `
query CustomerTiers($first: Int, $after: String) {
  customerTiers(first: $first, after: $after) {
    nodes {` + customerTierFields + `    }
    pageInfo {
      hasNextPage
      endCursor
    }
  }
}`

	MutationCustomerTierCreate = `
mutation CustomerTierCreate($input: CustomerTierCreateInput!) {
  customerTierCreate(input: $input) {
    success
    tier {` + customerTierFields + `    }
  }
}`

	MutationCustomerTierUpdate = `
mutation CustomerTierUpdate($id: String!, $input: CustomerTierUpdateInput!) {
  customerTierUpdate(id: $id, input: $input) {
    success
    tier {` + customerTierFields + `    }
  }
}`

	MutationCustomerTierDelete = `
mutation CustomerTierDelete($id: String!) {
  customerTierDelete(id: $id) {
    success
    entityId
  }
}`

	QueryCustomView = `
query CustomView($id: String!) {
  customView(id: $id) {` + customViewFields + `  }
}`

	QueryCustomViews = `
query CustomViews($first: Int, $after: String) {
  customViews(first: $first, after: $after) {
    nodes {` + customViewFields + `    }
    pageInfo {
      hasNextPage
      endCursor
    }
  }
}`

	MutationCustomViewCreate = `
mutation CustomViewCreate($input: CustomViewCreateInput!) {
  customViewCreate(input: $input) {
    success
    customView {` + customViewFields + `    }
  }
}`

	MutationCustomViewUpdate = `
mutation CustomViewUpdate($id: String!, $input: CustomViewUpdateInput!) {
  customViewUpdate(id: $id, input: $input) {
    success
    customView {` + customViewFields + `    }
  }
}`

	MutationCustomViewDelete = `
mutation CustomViewDelete($id: String!) {
  customViewDelete(id: $id) {
    success
    entityId
  }
}`
)

// AllDocuments maps every GraphQL operation name to its document for schema validation tests.
var AllDocuments = map[string]string{
	"QueryOrganization":                QueryOrganization,
	"MutationOrganizationUpdate":       MutationOrganizationUpdate,
	"QueryTeam":                        QueryTeam,
	"QueryTeamsByKey":                  QueryTeamsByKey,
	"QueryTeams":                       QueryTeams,
	"QueryWorkflowState":               QueryWorkflowState,
	"QueryWorkflowStates":              QueryWorkflowStates,
	"QueryIssueLabel":                  QueryIssueLabel,
	"QueryIssueLabels":                 QueryIssueLabels,
	"MutationTeamCreate":               MutationTeamCreate,
	"MutationTeamUpdate":               MutationTeamUpdate,
	"MutationTeamDelete":               MutationTeamDelete,
	"MutationWorkflowStateCreate":      MutationWorkflowStateCreate,
	"MutationWorkflowStateUpdate":      MutationWorkflowStateUpdate,
	"MutationWorkflowStateArchive":     MutationWorkflowStateArchive,
	"MutationIssueLabelCreate":         MutationIssueLabelCreate,
	"MutationIssueLabelUpdate":         MutationIssueLabelUpdate,
	"MutationIssueLabelDelete":         MutationIssueLabelDelete,
	"MutationIssueLabelRetire":         MutationIssueLabelRetire,
	"MutationIssueLabelRestore":        MutationIssueLabelRestore,
	"QueryUser":                        QueryUser,
	"QueryUsers":                       QueryUsers,
	"QueryTeamMembership":              QueryTeamMembership,
	"QueryTeamMemberships":             QueryTeamMemberships,
	"MutationTeamMembershipCreate":     MutationTeamMembershipCreate,
	"MutationTeamMembershipUpdate":     MutationTeamMembershipUpdate,
	"MutationTeamMembershipDelete":     MutationTeamMembershipDelete,
	"QueryTeamGitAutomationStates":     QueryTeamGitAutomationStates,
	"MutationGitAutomationStateCreate": MutationGitAutomationStateCreate,
	"MutationGitAutomationStateUpdate": MutationGitAutomationStateUpdate,
	"MutationGitAutomationStateDelete": MutationGitAutomationStateDelete,
	"QueryWebhook":                     QueryWebhook,
	"QueryWebhooks":                    QueryWebhooks,
	"MutationWebhookCreate":            MutationWebhookCreate,
	"MutationWebhookUpdate":            MutationWebhookUpdate,
	"MutationWebhookDelete":            MutationWebhookDelete,
	"QueryTemplate":                    QueryTemplate,
	"QueryTemplates":                   QueryTemplates,
	"MutationTemplateCreate":           MutationTemplateCreate,
	"MutationTemplateUpdate":           MutationTemplateUpdate,
	"MutationTemplateDelete":           MutationTemplateDelete,
	"QueryProjectStatus":               QueryProjectStatus,
	"QueryProjectStatuses":             QueryProjectStatuses,
	"MutationProjectStatusCreate":      MutationProjectStatusCreate,
	"MutationProjectStatusUpdate":      MutationProjectStatusUpdate,
	"MutationProjectStatusArchive":     MutationProjectStatusArchive,
	"QueryCustomerStatus":              QueryCustomerStatus,
	"QueryCustomerStatuses":            QueryCustomerStatuses,
	"MutationCustomerStatusCreate":     MutationCustomerStatusCreate,
	"MutationCustomerStatusUpdate":     MutationCustomerStatusUpdate,
	"MutationCustomerStatusDelete":     MutationCustomerStatusDelete,
	"QueryCustomerTier":                QueryCustomerTier,
	"QueryCustomerTiers":               QueryCustomerTiers,
	"MutationCustomerTierCreate":       MutationCustomerTierCreate,
	"MutationCustomerTierUpdate":       MutationCustomerTierUpdate,
	"MutationCustomerTierDelete":       MutationCustomerTierDelete,
	"QueryCustomView":                  QueryCustomView,
	"QueryCustomViews":                 QueryCustomViews,
	"MutationCustomViewCreate":         MutationCustomViewCreate,
	"MutationCustomViewUpdate":         MutationCustomViewUpdate,
	"MutationCustomViewDelete":         MutationCustomViewDelete,
}
