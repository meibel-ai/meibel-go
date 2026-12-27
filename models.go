package v2

import (
	"time"
)

// AgentDeployment represents the AgentDeployment type.
type AgentDeployment struct {
	Id string `json:"id"`
	// Unique among the agent's deployments; how sessions and shares address it.
	Name string `json:"name"`
	Description *string `json:"description,omitempty"`
	// The agent's permanent id.
	AgentId string `json:"agent_id"`
	// The version the deployment runs.
	VersionId string `json:"version_id"`
	// That version's two-word name.
	VersionName *string `json:"version_name,omitempty"`
	// A disabled deployment takes no new sessions.
	Enabled bool `json:"enabled"`
	// max_iterations_per_user_message and/or message_wait_timeout_seconds for new sessions.
	SessionDefaults map[string]interface{} `json:"session_defaults,omitempty"`
	ExecutionPolicyIds []string `json:"execution_policy_ids,omitempty"`
	ExecutionPolicy map[string]interface{} `json:"execution_policy,omitempty"`
	CreatedBy *string `json:"created_by,omitempty"`
	CreatedAt *time.Time `json:"created_at,omitempty"`
	UpdatedBy *string `json:"updated_by,omitempty"`
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
}

// AgentDeploymentChange represents the AgentDeploymentChange type.
type AgentDeploymentChange struct {
	Id string `json:"id"`
	// create, repoint, update, enable, disable, rename, delete or publish.
	Kind string `json:"kind"`
	Actor *string `json:"actor,omitempty"`
	FromVersionId *string `json:"from_version_id,omitempty"`
	ToVersionId *string `json:"to_version_id,omitempty"`
	Note *string `json:"note,omitempty"`
	Changes map[string]interface{} `json:"changes,omitempty"`
	// Where the change came from: api, dashboard, or null.
	Source *string `json:"source,omitempty"`
	CreatedAt *time.Time `json:"created_at,omitempty"`
}

// AgentDeploymentHistoryResponse represents the AgentDeploymentHistoryResponse type.
type AgentDeploymentHistoryResponse struct {
	Data []AgentDeploymentChange `json:"data"`
}

// AgentDeploymentsResponse represents the AgentDeploymentsResponse type.
type AgentDeploymentsResponse struct {
	Data []AgentDeployment `json:"data"`
}

// AgentDetailResponse represents the AgentDetailResponse type.
type AgentDetailResponse struct {
	Id string `json:"id"`
	Name string `json:"name"`
	DisplayName string `json:"display_name"`
	CatalogUrn string `json:"catalog_urn"`
	Version string `json:"version"`
	ParentVersion *string `json:"parent_version,omitempty"`
	Type string `json:"type"`
	Description *string `json:"description,omitempty"`
	LlmModel string `json:"llm_model"`
	FallbackModels []string `json:"fallback_models"`
	Datasources []string `json:"datasources"`
	Instructions string `json:"instructions"`
	Tools []map[string]interface{} `json:"tools"`
	Artifacts []string `json:"artifacts"`
	ConfidenceConfigs []string `json:"confidence_configs"`
	Temperature interface{} `json:"temperature"`
	MaxTokens *int64 `json:"max_tokens,omitempty"`
	Tags []string `json:"tags"`
	Icon *string `json:"icon,omitempty"`
	CreatedBy *string `json:"created_by,omitempty"`
	CreatedAt *time.Time `json:"created_at,omitempty"`
	// Execution policy applied to this agent's sessions.
	ExecutionPolicy *ExecutionPolicy `json:"execution_policy,omitempty"`
	ExecutionPolicyIds []string `json:"execution_policy_ids,omitempty"`
	LastExecutionStatus *string `json:"last_execution_status,omitempty"`
	LastExecutionTime *time.Time `json:"last_execution_time,omitempty"`
	// The agent's permanent id, the same across all its versions (`id` is this version's id). Use it with the `/agents/{agent_id}` routes. Null for an agent saved before permanent ids.
	AgentId *string `json:"agent_id,omitempty"`
}

// TemperatureFloat64 returns Temperature as a float64; ok is false when it is unset.
func (m AgentDetailResponse) TemperatureFloat64() (value float64, ok bool) {
	return NumberAsFloat64(m.Temperature)
}

// AgentExecutionDetailsResponse A session's details, including where it ran and who started it.
type AgentExecutionDetailsResponse struct {
	AgentId string `json:"agent_id"`
	AgentName string `json:"agent_name"`
	Version string `json:"version"`
	Status string `json:"status"`
	IsPinned *bool `json:"is_pinned,omitempty"`
	Messages []MessageEntry `json:"messages"`
	ToolActivity []ToolActivityEntry `json:"tool_activity"`
	TokenUsage []map[string]interface{} `json:"token_usage"`
	FileParsing []FileParseEntry `json:"file_parsing"`
	Result []ArtifactEntry `json:"result"`
	// max_iterations_per_user_message and/or message_wait_timeout_seconds
	SessionExecutionPolicy map[string]interface{} `json:"session_execution_policy,omitempty"`
	// max_iterations_per_user_message and/or message_wait_timeout_seconds
	EffectiveExecutionPolicy map[string]interface{} `json:"effective_execution_policy,omitempty"`
	// The agent's permanent id. `agent_id` here is the id of the version the session ran.
	PermanentAgentId *string `json:"permanent_agent_id,omitempty"`
	// The deployment the session ran on; null when it ran on none.
	DeploymentId *string `json:"deployment_id,omitempty"`
	// The Meibel user id of whoever started the session; null when not recorded.
	Owner *string `json:"owner,omitempty"`
	// Where the session started: `new_session`, `builder_test`, `try`, `share` or `api`. Null for sessions started before this was recorded.
	Source *string `json:"source,omitempty"`
}

// AgentIdentityContext Identifies the agent, workflow, and tool context that produced the scored output.
type AgentIdentityContext struct {
	// Your customer identifier.
	CustomerId string `json:"customer_id"`
	// The project this scoring job belongs to.
	ProjectId string `json:"project_id"`
	// Name of the agent that produced the scored output.
	AgentName *string `json:"agent_name,omitempty"`
	// Version of the agent that produced the scored output.
	AgentVersion *string `json:"agent_version,omitempty"`
	// Unique identifier for the agent session that produced the scored output.
	AgentSessionId *string `json:"agent_session_id,omitempty"`
	// The agent turn number within the session, if applicable.
	AgentTurn *int64 `json:"agent_turn,omitempty"`
	// Name of the workflow the agent is part of, if applicable.
	AgentWorkflowName *string `json:"agent_workflow_name,omitempty"`
	// Version of the workflow the agent is part of.
	AgentWorkflowVersion *string `json:"agent_workflow_version,omitempty"`
	// Unique identifier for the workflow session, if the agent runs within a workflow.
	AgentWorkflowSessionId *string `json:"agent_workflow_session_id,omitempty"`
	// Identifier of the batch definition this job belongs to, if applicable.
	BatchDefinitionId *string `json:"batch_definition_id,omitempty"`
	// Identifier of the batch execution this job belongs to, if applicable.
	BatchExecutionId *string `json:"batch_execution_id,omitempty"`
	// Identifier of the tool that produced the scored output, if applicable.
	ToolId *string `json:"tool_id,omitempty"`
	// Identifier of the specific tool instance.
	ToolInstanceId *string `json:"tool_instance_id,omitempty"`
	// Unique identifier for the tool execution that produced the scored output.
	ToolExecutionId *string `json:"tool_execution_id,omitempty"`
}

// AgentListResponse represents the AgentListResponse type.
type AgentListResponse struct {
	Data []AgentSummary `json:"data"`
	Total int64 `json:"total"`
	Offset int64 `json:"offset"`
	Limit *int64 `json:"limit,omitempty"`
}

// AgentSummary represents the AgentSummary type.
type AgentSummary struct {
	Id string `json:"id"`
	Name string `json:"name"`
	DisplayName string `json:"display_name"`
	Description *string `json:"description,omitempty"`
	Version string `json:"version"`
	// Lifecycle state of the returned version: "draft" or "published".
	Type string `json:"type"`
	LlmModel string `json:"llm_model"`
	ToolCount int64 `json:"tool_count"`
	DatasourceCount int64 `json:"datasource_count"`
	// Agent tags, e.g. 'batch-agent' and 'batch-definition:<id>' on agents a unified batch definition created.
	Tags []string `json:"tags,omitempty"`
	LastExecutionStatus *string `json:"last_execution_status,omitempty"`
	LastExecutionTime *time.Time `json:"last_execution_time,omitempty"`
	// The agent's permanent id, the same across all its versions (`id` is this version's id). Use it with the `/agents/{agent_id}` routes. Null for an agent saved before permanent ids.
	AgentId *string `json:"agent_id,omitempty"`
}

// AgentToolDefinition AgentToolDefinition
type AgentToolDefinition struct {
	// Instance name - what the LLM sees and calls
	Name string `json:"name"`
	// Tool type: rag_search, database_query, etc.
	Type string `json:"type"`
	// Description shown to LLM
	Description *string `json:"description,omitempty"`
	// Tool config passed to activity via tool_context (datasource_id, base_prompt, etc.)
	Config map[string]interface{} `json:"config,omitempty"`
	// max_iterations_per_user_message and/or message_wait_timeout_seconds
	ParametersSchema map[string]interface{} `json:"parameters_schema,omitempty"`
	// When to use this tool (injected into system prompt)
	UseFor []string `json:"use_for,omitempty"`
	// When NOT to use this tool (injected into system prompt)
	AvoidFor []string `json:"avoid_for,omitempty"`
	// If true, workflow pauses for human approval before executing this tool
	RequireApproval *bool `json:"require_approval,omitempty"`
	// Message to display when requesting approval (supports {{variable}} templates)
	ApprovalMessage *string `json:"approval_message,omitempty"`
}

// AgentVersion represents the AgentVersion type.
type AgentVersion struct {
	// The version's number within the agent.
	Version *int64 `json:"version,omitempty"`
	// The version's id.
	VersionId string `json:"version_id"`
	// The version's two-word name.
	VersionName string `json:"version_name"`
	// The number of the version it was saved from.
	ParentVersion *int64 `json:"parent_version,omitempty"`
	// Whether this is the agent's current version.
	IsCurrent bool `json:"is_current"`
	CreatedBy *string `json:"created_by,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// AgentVersionChange represents the AgentVersionChange type.
type AgentVersionChange struct {
	// update (a save), restore, publish, or delete.
	Kind string `json:"kind"`
	Actor *string `json:"actor,omitempty"`
	FromVersion *int64 `json:"from_version,omitempty"`
	FromVersionId *string `json:"from_version_id,omitempty"`
	ToVersion *int64 `json:"to_version,omitempty"`
	ToVersionId *string `json:"to_version_id,omitempty"`
	Note *string `json:"note,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// AgentVersionDetailResponse One version's full configuration. `id` is the version id and `version` its two-word name.
type AgentVersionDetailResponse struct {
	Id string `json:"id"`
	Name string `json:"name"`
	DisplayName string `json:"display_name"`
	CatalogUrn string `json:"catalog_urn"`
	Version string `json:"version"`
	ParentVersion *string `json:"parent_version,omitempty"`
	Type string `json:"type"`
	Description *string `json:"description,omitempty"`
	LlmModel string `json:"llm_model"`
	FallbackModels []string `json:"fallback_models"`
	Datasources []string `json:"datasources"`
	Instructions string `json:"instructions"`
	Tools []map[string]interface{} `json:"tools"`
	Artifacts []string `json:"artifacts"`
	ConfidenceConfigs []string `json:"confidence_configs"`
	Temperature interface{} `json:"temperature"`
	MaxTokens *int64 `json:"max_tokens,omitempty"`
	Tags []string `json:"tags"`
	Icon *string `json:"icon,omitempty"`
	CreatedBy *string `json:"created_by,omitempty"`
	CreatedAt *time.Time `json:"created_at,omitempty"`
	// Execution policy applied to this agent's sessions.
	ExecutionPolicy *ExecutionPolicy `json:"execution_policy,omitempty"`
	ExecutionPolicyIds []string `json:"execution_policy_ids,omitempty"`
	LastExecutionStatus *string `json:"last_execution_status,omitempty"`
	LastExecutionTime *time.Time `json:"last_execution_time,omitempty"`
	// The agent's permanent id, the same across all its versions (`id` is this version's id). Use it with the `/agents/{agent_id}` routes. Null for an agent saved before permanent ids.
	AgentId *string `json:"agent_id,omitempty"`
	// The version's number within the agent.
	VersionNumber *int64 `json:"version_number,omitempty"`
	// Whether this is the agent's current version.
	IsCurrent *bool `json:"is_current,omitempty"`
}

// TemperatureFloat64 returns Temperature as a float64; ok is false when it is unset.
func (m AgentVersionDetailResponse) TemperatureFloat64() (value float64, ok bool) {
	return NumberAsFloat64(m.Temperature)
}

// AgentVersionHistoryResponse represents the AgentVersionHistoryResponse type.
type AgentVersionHistoryResponse struct {
	Data []AgentVersionChange `json:"data"`
}

// AgentVersionListResponse represents the AgentVersionListResponse type.
type AgentVersionListResponse struct {
	Data []AgentVersionSummary `json:"data"`
	Total int64 `json:"total"`
	Offset int64 `json:"offset"`
	Limit *int64 `json:"limit,omitempty"`
}

// AgentVersionSummary represents the AgentVersionSummary type.
type AgentVersionSummary struct {
	Id string `json:"id"`
	DisplayName string `json:"display_name"`
	Version string `json:"version"`
	ParentVersion *string `json:"parent_version,omitempty"`
	Description *string `json:"description,omitempty"`
	LlmModel string `json:"llm_model"`
	CreatedAt *time.Time `json:"created_at,omitempty"`
	CreatedBy *string `json:"created_by,omitempty"`
	IsPublished bool `json:"is_published"`
	PublishedAt *time.Time `json:"published_at,omitempty"`
	CommitMessage *string `json:"commit_message,omitempty"`
}

// AllowedStream A stream a config allows, and which of its columns are allowed.
type AllowedStream struct {
	// Stream name
	Name string `json:"name"`
	// Allowed columns — '*' for all, or a list of column names
	Columns interface{} `json:"columns,omitempty"`
}

// Artifact A generated artifact/file from the chat agent.
type Artifact struct {
	ArtifactId string `json:"artifact_id"`
	Filename string `json:"filename"`
	MimeType string `json:"mime_type"`
	Content *string `json:"content,omitempty"`
	StorageUrl *string `json:"storage_url,omitempty"`
	SizeBytes *int64 `json:"size_bytes,omitempty"`
	CreatedAt *string `json:"created_at,omitempty"`
}

// ArtifactEntry ArtifactEntry
type ArtifactEntry struct {
	Name string `json:"name"`
	Content *string `json:"content,omitempty"`
	FileType string `json:"file_type"`
}

// ArtifactSchemaListResponse represents the ArtifactSchemaListResponse type.
type ArtifactSchemaListResponse struct {
	Data []ArtifactSchemaSummary `json:"data"`
	Total int64 `json:"total"`
}

// ArtifactSchemaResponse represents the ArtifactSchemaResponse type.
type ArtifactSchemaResponse struct {
	Id string `json:"id"`
	Name string `json:"name"`
	DisplayName string `json:"display_name"`
	Version string `json:"version"`
	ParentVersion *string `json:"parent_version,omitempty"`
	Type string `json:"type"`
	Description string `json:"description"`
	Required bool `json:"required"`
	SchemaDef map[string]interface{} `json:"schema_def"`
	MaxSizeBytes *int64 `json:"max_size_bytes,omitempty"`
	StorageStrategy string `json:"storage_strategy"`
	CreatedBy *string `json:"created_by,omitempty"`
	CreatedAt *time.Time `json:"created_at,omitempty"`
}

// ArtifactSchemaSummary represents the ArtifactSchemaSummary type.
type ArtifactSchemaSummary struct {
	Id string `json:"id"`
	Name string `json:"name"`
	Description string `json:"description"`
	Type string `json:"type"`
	FieldsSummary []FieldSummary `json:"fields_summary"`
}

// ArtifactStorageStrategy represents the possible values for ArtifactStorageStrategy.
type ArtifactStorageStrategy string

const (
	ArtifactStorageStrategyInline ArtifactStorageStrategy = "inline"
	ArtifactStorageStrategyGcs ArtifactStorageStrategy = "gcs"
	ArtifactStorageStrategyAuto ArtifactStorageStrategy = "auto"
)

// ArtifactType represents the possible values for ArtifactType.
type ArtifactType string

const (
	ArtifactTypeJson ArtifactType = "json"
	ArtifactTypeMarkdown ArtifactType = "markdown"
	ArtifactTypeCsv ArtifactType = "csv"
	ArtifactTypeYaml ArtifactType = "yaml"
	ArtifactTypeText ArtifactType = "text"
	ArtifactTypeHtml ArtifactType = "html"
	ArtifactTypePdf ArtifactType = "pdf"
)

// BatchDefinitionFilters Recipe-level filters. element_ids belongs here; per-execution overrides use BatchInputOverrides on the execution row.
type BatchDefinitionFilters struct {
	// Filter Data Elements by name pattern (regex)
	Regex *string `json:"regex,omitempty"`
	// Filter Data Elements by content type
	MediaTypes []string `json:"media_types,omitempty"`
	// Recipe-pinned subset of Data Element IDs (at most 25,000).
	ElementIds []string `json:"element_ids,omitempty"`
	// Glob patterns of input files to skip, e.g. `["*.tmp", "__MACOSX/"]`. Absent, null or `[]` = skip nothing; a list is used exactly as given. A pattern without `/` matches a file name (the last path segment) in any folder; a pattern ending in `/` (no other `/`) matches a folder name anywhere in the path, so everything under it is skipped. `*` matches any characters within one name, `?` exactly one; matching ignores case. Any other `/` (leading or in the middle) and `**` are rejected, as are empty patterns, control characters, patterns over 200 characters and more than 100 patterns. On update, a `filters` object without `exclude` (or with null) keeps the current list.
	Exclude []string `json:"exclude,omitempty"`
}

// BatchDefinitionResponse Full BatchDefinition snapshot.
type BatchDefinitionResponse struct {
	Id string `json:"id"`
	CustomerId string `json:"customer_id"`
	ProjectId string `json:"project_id"`
	Name string `json:"name"`
	Version string `json:"version"`
	ParentVersion string `json:"parent_version"`
	CatalogUrn string `json:"catalog_urn"`
	AgentUrn string `json:"agent_urn"`
	AgentSpecJson map[string]interface{} `json:"agent_spec_json"`
	InputDatasourceId string `json:"input_datasource_id"`
	// max_iterations_per_user_message and/or message_wait_timeout_seconds
	Filters map[string]interface{} `json:"filters,omitempty"`
	OutputDatasourceId *string `json:"output_datasource_id,omitempty"`
	UserMessage *string `json:"user_message,omitempty"`
	Concurrency int64 `json:"concurrency"`
	RetryLimit int64 `json:"retry_limit"`
	Description *string `json:"description,omitempty"`
	ExecutionPolicy *ExecutionPolicy `json:"execution_policy,omitempty"`
	ExecutionPolicyIds []string `json:"execution_policy_ids,omitempty"`
	Mode *string `json:"mode,omitempty"`
	// 'extract' and 'transform' modes only: time limit for one attempt at the whole item, in seconds (60-21600). Null = the default (24 hours). Unified definitions use attempt_timeout_seconds instead; item_timeout_seconds on a unified definition is a 422.
	ItemTimeoutSeconds *int64 `json:"item_timeout_seconds,omitempty"`
	// Unified mode only. Time limit for one attempt of one unit: the whole file for a single-file item, one sheet for a workbook. The same limit applies to items and sheets, and each retry is a new attempt with its own limit. Default 86,400 s (1 day). Replaces item_timeout_seconds on unified definitions. In seconds (60-604800); null = the default. Null for other modes, and for unified definitions using the default.
	AttemptTimeoutSeconds *int64 `json:"attempt_timeout_seconds,omitempty"`
	// Unified mode: catalog URN of the transform agent version this definition pins; null for other modes.
	TransformAgentUrn *string `json:"transform_agent_urn,omitempty"`
	// max_iterations_per_user_message and/or message_wait_timeout_seconds
	TransformAgentSpecJson map[string]interface{} `json:"transform_agent_spec_json,omitempty"`
	// Unified mode: URN of the target artifact; null for other modes. The artifact describes ONE record. Each output file (one per input file) is a list of records: 0, 1 or N, always a list. If the artifact's top level is already an array, its `items` is used as the record and the create/update response carries a warning.
	ArtifactUrn *string `json:"artifact_urn,omitempty"`
	// Unified mode: extraction-specific instructions given to both agents (appended to the extract agent's instructions, passed to transform_file as `guidance`); null when none or for other modes.
	GuidancePrompt *string `json:"guidance_prompt,omitempty"`
	// Unified mode only. Trigger: an item (input file) yields no usable records (the run was clean but produced zero records, or every field of every record is empty). When true (default): the item fails, with a fatal 'no_records_extracted' issue, or 'empty_input' when every sheet of the file is blank. When false: the item succeeds with an 'empty_output' / 'empty_input' warning. Every definition has a value (default true); other modes ignore it.
	FailItemOnNoRecords *bool `json:"fail_item_on_no_records,omitempty"`
	// Unified mode only. Trigger: a non-blank sheet of a structured file yields no usable records. When true: the item fails with a fatal 'no_records_extracted' issue naming the sheet. When false (default): the item carries a per-sheet warning instead. Blank sheets never fail an item on their own. Every definition has a value (default false); other modes ignore it.
	FailItemOnSubItemNoRecords *bool `json:"fail_item_on_sub_item_no_records,omitempty"`
	// Unified mode only. Trigger: a sheet of a workbook fails (any 'process_failed' cause). When true (default, the behaviour before this setting existed): the item fails and the other sheets' outputs are removed. When false: the other sheets' outputs are kept and the item succeeds; the failed sheet is reported as a sheet-level error (code 'sub_item_failed', severity 'error', with the sheet name and its error message). If every sheet fails, the item fails either way. Every definition has a value (default true); other modes ignore it.
	FailItemOnSubItemError *bool `json:"fail_item_on_sub_item_error,omitempty"`
	// Unified mode only, and only for structured inputs (CSV, TSV, JSON, JSONL, XLSX, XLS, Parquet: the files that go to the transform agent). Trigger: a source row that the extraction treats as a record has no value in the source for one of the artifact's required fields. When true (default, the behaviour before this setting existed): the sheet or file holding that row fails (a failed sheet is then handled by fail_item_on_sub_item_error). When false: such rows are left out of the output and listed for review (an audit file next to the output and a 'source_missing_required_values' warning). A required value that is present in the source but missing from the output is always an error, whatever this setting. On unstructured inputs (PDFs and other files that go to the extract agent) a missing required value is always a failure; this setting does not apply to them. Every definition has a value (default true); other modes ignore it.
	FailOnSourceMissingRequiredValues *bool `json:"fail_on_source_missing_required_values,omitempty"`
	// Unified mode only. Trigger: a workbook has hidden or very-hidden sheets. When true (default): those sheets are skipped (not transformed, no output file) and the item carries a 'hidden_sub_items_skipped' warning (category 'input', severity 'info') listing them. When false: hidden sheets are transformed like visible ones. Every definition has a value (default true); other modes ignore it.
	SkipHiddenSubItems *bool `json:"skip_hidden_sub_items,omitempty"`
	// Unified mode only. Confidence scoring modules run on this definition's items, by module name, like an agent's `confidence_configs`. A unified definition can run 'artifact_extraction_quality' (scores the records extracted from unstructured files) and 'field_extraction_quality' (scores the output of structured files); each module scores only the files it applies to. `[]` = no confidence scoring. The list of confidence scoring modules says which ones an environment has and, in `unified_batch_route`, which files each one scores in a unified batch. The modules this definition runs; null for other modes (their agent's own `confidence_configs` decides).
	ConfidenceConfigs []string `json:"confidence_configs,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	CreatedBy string `json:"created_by"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
	// Deprecated: removed from the API; ignored and not sent. Scheduled batch definitions were removed.
	RecurrenceCron *string `json:"-"`
}

// BatchExecutionItemState One item of a batch execution: its live state and, once an attempt has settled, its full result.
type BatchExecutionItemState struct {
	// The input data element
	DataElementId *string `json:"data_element_id,omitempty"`
	// The input file's name
	Filename *string `json:"filename,omitempty"`
	// Unified runs: 'extract' or 'transform'
	Route *string `json:"route,omitempty"`
	// queued, running, retrying, succeeded, failed, skipped or cancelled
	State *string `json:"state,omitempty"`
	// The current (or last) attempt; 0 before the first
	Attempt *int64 `json:"attempt,omitempty"`
	MaxAttempts *int64 `json:"max_attempts,omitempty"`
	// Increases with every state change of the item
	Version *int64 `json:"version,omitempty"`
	Error *string `json:"error,omitempty"`
	// Output artifact names
	OutputArtifacts []string `json:"output_artifacts,omitempty"`
	IssueCounts map[string]int64 `json:"issue_counts,omitempty"`
	Issues []map[string]interface{} `json:"issues,omitempty"`
	IssuesTruncated *bool `json:"issues_truncated,omitempty"`
	IssuesOmitted *int64 `json:"issues_omitted,omitempty"`
	QueuedAt *string `json:"queued_at,omitempty"`
	StartedAt *string `json:"started_at,omitempty"`
	FinishedAt *string `json:"finished_at,omitempty"`
	StateChangedAt *string `json:"state_changed_at,omitempty"`
	AttemptTimes []map[string]interface{} `json:"attempt_times,omitempty"`
	// The item's full result (outputs, error, warnings, issues, attempts, timestamps), the same shape as a batch execution's items[] used to be. Null while the item has no settled attempt.
	Result *BatchItemResult `json:"result,omitempty"`
}

// BatchExecutionItemsPage One page of a batch execution's items, ordered by data_element_id.
type BatchExecutionItemsPage struct {
	BatchExecutionId string `json:"batch_execution_id"`
	BatchStatus *string `json:"batch_status,omitempty"`
	TotalItems *int64 `json:"total_items,omitempty"`
	Succeeded *int64 `json:"succeeded,omitempty"`
	Failed *int64 `json:"failed,omitempty"`
	Skipped *int64 `json:"skipped,omitempty"`
	Active *int64 `json:"active,omitempty"`
	RetryQueue *int64 `json:"retry_queue,omitempty"`
	TotalRetries *int64 `json:"total_retries,omitempty"`
	OutputDatasourceId *string `json:"output_datasource_id,omitempty"`
	// Where the items come from: 'table' (stored results), 'workflow' (a running batch's live state), 'stored' (results of an older finished batch) or 'unavailable' (counters only).
	Source *string `json:"source,omitempty"`
	Items []BatchExecutionItemState `json:"items,omitempty"`
	// Pass as `after` to read the next page; null on the last page
	NextAfter *string `json:"next_after,omitempty"`
}

// BatchExecutionResponse Response shape for a single batch execution. The legacy `batch_spec_json` / `agent_spec_json` / `agent_urn` / `input_datasource_id` fields are kept for client compatibility; they are filled from the linked batch definition.
type BatchExecutionResponse struct {
	// Execution ID.
	Id string `json:"id"`
	// FK to the BatchDefinition this execution ran against
	BatchDefinitionId string `json:"batch_definition_id"`
	CustomerId string `json:"customer_id"`
	ProjectId string `json:"project_id"`
	AgentUrn *string `json:"agent_urn,omitempty"`
	// max_iterations_per_user_message and/or message_wait_timeout_seconds
	BatchSpecJson map[string]interface{} `json:"batch_spec_json,omitempty"`
	AgentSpecJson map[string]interface{} `json:"agent_spec_json,omitempty"`
	// Unified mode: catalog URN of the transform agent the definition pins; null for other modes.
	TransformAgentUrn *string `json:"transform_agent_urn,omitempty"`
	// max_iterations_per_user_message and/or message_wait_timeout_seconds
	TransformAgentSpecJson map[string]interface{} `json:"transform_agent_spec_json,omitempty"`
	// Unified mode: the confidence scoring modules this run's items were scored with (its definition version's `confidence_configs`). A module not listed was not run, so its missing scores are expected. Null for other modes, whose agent's own `confidence_configs` (in `agent_spec_json`) decides.
	ConfidenceConfigs []string `json:"confidence_configs,omitempty"`
	InputDatasourceId *string `json:"input_datasource_id,omitempty"`
	OutputDatasourceId *string `json:"output_datasource_id,omitempty"`
	// max_iterations_per_user_message and/or message_wait_timeout_seconds
	InputOverrides map[string]interface{} `json:"input_overrides,omitempty"`
	TotalItems *int64 `json:"total_items,omitempty"`
	Succeeded *int64 `json:"succeeded,omitempty"`
	Failed *int64 `json:"failed,omitempty"`
	// Unified mode: items not processed because the unstructured file had no parsed copy yet (item status 'skipped'). Counted in `total_items`, not in succeeded or failed. Null when not recorded.
	Skipped *int64 `json:"skipped,omitempty"`
	// Deprecated: use `issue_counts`. Null on unified runs, and always null for 'extract' / 'transform' runs.
	WarningCounts map[string]int64 `json:"warning_counts,omitempty"`
	// Deprecated: use `issue_counts`. Null on unified runs, and always null for 'extract' / 'transform' runs.
	WarningCategoryCounts map[string]int64 `json:"warning_category_counts,omitempty"`
	// Unified mode: issue totals over every item, succeeded and failed, by_severity, by_category and by_code; each entry has occurrences (issues, summed over their count) and items (items with at least one such issue). The gap between errors and fatal issues is what the definition's settings tolerated. Null for 'extract' / 'transform' runs and for older runs that did not record issues.
	IssueCounts *IssueCounts `json:"issue_counts,omitempty"`
	// Unified mode: sheets that failed across the run, including those tolerated because fail_item_on_sub_item_error is false (their item succeeded). Null for 'extract' / 'transform' runs and for older runs that did not record them.
	FailedSubItems *int64 `json:"failed_sub_items,omitempty"`
	StartTime time.Time `json:"start_time"`
	EndTime *time.Time `json:"end_time,omitempty"`
	Status string `json:"status"`
	// Overall error message
	Error *string `json:"error,omitempty"`
	// Per-item results of older runs. Null when `items_paged` is true: read the items from `GET /batch-executions/id/{execution_id}/items` instead (each item's `result` has this shape).
	Items []BatchItemResult `json:"items,omitempty"`
	// Where a finished run's files landed (unified runs whose items are paged, `items_paged`). Null while running, for runs with no issues (extract / transform), and for runs with inline `items` (compute it from those).
	ItemBuckets *RunItemBuckets `json:"item_buckets,omitempty"`
	// True when the run's items are only available paged, from `GET /batch-executions/id/{execution_id}/items` (up to 25,000 items). `items` is then null.
	ItemsPaged *bool `json:"items_paged,omitempty"`
	// The number of input files skipped because they matched the definition's `filters.exclude`; they never became items (not counted in `total_items`). Set once the input listing has finished (0 when nothing was excluded); null before that, and for runs that do not record it.
	ExcludedFiles *int64 `json:"excluded_files,omitempty"`
	// Up to 5 names of the input files skipped because they matched the definition's `filters.exclude` (they never became items), in listing order. Set (possibly empty) when `excluded_files` is set; null otherwise.
	ExcludedFileExamples []string `json:"excluded_file_examples,omitempty"`
}

// BatchItemAttemptTime One attempt of an item.
type BatchItemAttemptTime struct {
	// 1 for the first attempt
	Attempt *int64 `json:"attempt,omitempty"`
	// When the attempt started. ISO-8601 UTC with microseconds and a trailing Z, e.g. 2026-11-10T13:34:23.815696Z.
	StartedAt *string `json:"started_at,omitempty"`
	// When the attempt settled; null while it runs. ISO-8601 UTC with microseconds and a trailing Z, e.g. 2026-11-10T13:34:23.815696Z.
	EndedAt *string `json:"ended_at,omitempty"`
}

// BatchItemIssue One thing worth reporting about an item: a failure, a problem that was tolerated, or a fact.
type BatchItemIssue struct {
	// What happened, e.g. 'required_value_missing'. Each code has a fixed severity and category; see BATCH_DEFINITION_API.md, 'Issues', for the list.
	Code string `json:"code"`
	// 'error': something failed or was lost. 'warning': the output may be incomplete or questionable. 'info': a fact with no quality impact. Fixed per code; a definition setting never changes it.
	Severity IssueSeverity `json:"severity"`
	// The kind of problem, for filtering.
	Category IssueCategory `json:"category"`
	// Whether this issue failed its unit (the item, or the sheet). Decided by the setting named in decided_by, or fixed for the code when decided_by is null.
	Fatal bool `json:"fatal"`
	// Whether running the unit again could give a different result. False only when the cause was proven to lie in the input or in the configuration. A setting never changes it.
	Retryable bool `json:"retryable"`
	// The definition setting that made the issue fatal or not (e.g. 'fail_item_on_sub_item_error'). Null when no setting governs it.
	DecidedBy *string `json:"decided_by,omitempty"`
	// Where the issue happened.
	Scope *IssueScope `json:"scope,omitempty"`
	// A self-contained, human-readable explanation. Never contains cell values.
	Message string `json:"message"`
	// How many occurrences this issue stands for (e.g. rows).
	Count *int64 `json:"count,omitempty"`
	// The attempt of the unit that produced the issue: 1 for the first, 2 for the first retry.
	Attempt *int64 `json:"attempt,omitempty"`
	// Code-specific data, documented per code. Not needed to sort, filter or flag issues.
	Details map[string]interface{} `json:"details,omitempty"`
}

// BatchItemResult Per-item result of a batch execution.
type BatchItemResult struct {
	InputDataElementId string `json:"input_data_element_id"`
	Filename string `json:"filename"`
	Status string `json:"status"`
	// The input data element's path relative to the input datasource's root (e.g. 'folderA/spec.pdf'; an archive member 'folderA/thread.eml/quote.pdf'). `filename` stays the display name. Null for items from older runs, whose filenames were unique within the run.
	SourcePath *string `json:"source_path,omitempty"`
	Error *string `json:"error,omitempty"`
	// Deprecated and always null: use the code of the item's fatal issue in `issues`.
	ErrorReason *string `json:"error_reason,omitempty"`
	OutputArtifacts []map[string]interface{} `json:"output_artifacts,omitempty"`
	Attempts *int64 `json:"attempts,omitempty"`
	// Deprecated (unified runs): use `issues`. On unified runs this list is derived from `issues` and will be removed for unified runs once `issues` is complete; 'extract' / 'transform' runs keep it unchanged. Non-fatal findings about the item; a succeeded item can carry them. Each is an object with a 'code' and a 'category' to filter on, plus code-specific keys. On unified runs a 'severity' key is not returned (use issues[].severity); warnings of other modes never had one. Category 'input' (unified mode): 'empty_input' (the input, or a sheet of it, is blank; artifact, filenames) and 'hidden_sub_items_skipped' (hidden or very-hidden sheets of the workbook were skipped because the definition's skip_hidden_sub_items is true; artifact, filename = the workbook, sheets = the skipped sheet names). Category 'output_quality' (unified mode): 'empty_output' (the run was clean but yielded no records, or every field of every record empty; artifacts, filenames), 'mostly_empty_record' (records with at least 80% of their fields empty; artifact, filename, message, records, fields, mostly_empty_records = 0-based indices (first 20), mostly_empty_record_count) and 'mostly_empty_output' (at least half of the records are mostly empty; artifact, filename, message, records, fields, empty_values, empty_fields, mostly_empty_record_count), and 'sub_item_failed' (a sheet failed and the definition's fail_item_on_sub_item_error is false, so the other sheets were kept; artifact, filename, sheet, message, retryable) and 'source_missing_required_values' (rows whose source has no value for a required field were left out because the definition's fail_on_source_missing_required_values is false; structured inputs only; the full list is in a '.skipped.json' file next to the output). Category 'schema_mismatch': 'unrecognized_artifact_key' (keys, declared_empty), 'unrecognized_nested_field' (paths, total), 'missing_required_artifact'. Category 'serialization': 'artifact_serialization_failed'. Category 'grounding': 'bbox_extraction_failed' (artifact). Unknown codes have category 'other'. Warnings from older runs may have no category. Empty when there are none.
	Warnings []map[string]interface{} `json:"warnings,omitempty"`
	// Unified mode: every error, warning and info about the item, succeeded or failed, as one typed list. Each issue has a code, a severity ('info' / 'warning' / 'error', fixed per code), a category, whether it was fatal (failed its unit: the item or a sheet), whether it is retryable, the setting that decided fatal (decided_by), where it happened (scope), a self-contained message, a count, the attempt that produced it, and code-specific details. The item's status and error are derived from its issues. Null for 'extract' / 'transform' runs and for items from older runs that did not record issues.
	Issues []BatchItemIssue `json:"issues,omitempty"`
	// Unified mode: the item's overall time limit in seconds, computed as attempt_timeout_seconds x units x (1 + retry_limit) plus a margin, where units is 1 for a single file and the number of data sheets for a workbook. A ceiling, not an expected runtime (a UI can show "may take up to N"). Null for 'extract' / 'transform' runs and for items from older runs.
	TimeoutSeconds *int64 `json:"timeout_seconds,omitempty"`
	// When the batch listed the item (every item, skipped included). ISO-8601 UTC with microseconds and a trailing Z, e.g. 2026-11-10T13:34:23.815696Z. Null for items from older runs.
	QueuedAt *string `json:"queued_at,omitempty"`
	// When the item's first attempt started. ISO-8601 UTC with microseconds and a trailing Z, e.g. 2026-11-10T13:34:23.815696Z. Null if it never ran, or for items from older runs.
	StartedAt *string `json:"started_at,omitempty"`
	// When the item reached its final state (succeeded, failed, cancelled or skipped). ISO-8601 UTC with microseconds and a trailing Z, e.g. 2026-11-10T13:34:23.815696Z. Null for items from older runs.
	FinishedAt *string `json:"finished_at,omitempty"`
	// When the item entered its current state. A stored item is final, so this is its `finished_at` when no separate state change was recorded. ISO-8601 UTC with microseconds and a trailing Z, e.g. 2026-11-10T13:34:23.815696Z. Null for items from older runs.
	StateChangedAt *string `json:"state_changed_at,omitempty"`
	// One entry per attempt: {attempt, started_at, ended_at} (ended_at null while it runs). Timestamps: ISO-8601 UTC with microseconds and a trailing Z, e.g. 2026-11-10T13:34:23.815696Z. Null for items from older runs.
	AttemptTimes []BatchItemAttemptTime `json:"attempt_times,omitempty"`
}

// BodySendChatMessageStream represents the Body_sendChatMessageStream type.
type BodySendChatMessageStream struct {
	UserMessage *string `json:"user_message,omitempty"`
	TimeoutSeconds *int64 `json:"timeout_seconds,omitempty"`
	IncludeThinking *bool `json:"include_thinking,omitempty"`
	IncludeToolActivity *bool `json:"include_tool_activity,omitempty"`
	Pages []string `json:"pages,omitempty"`
	Files []string `json:"files,omitempty"`
}

// BodySendRun represents the Body_sendRun type.
type BodySendRun struct {
	UserMessage *string `json:"user_message,omitempty"`
	TimeoutSeconds *int64 `json:"timeout_seconds,omitempty"`
	IncludeThinking *bool `json:"include_thinking,omitempty"`
	IncludeToolActivity *bool `json:"include_tool_activity,omitempty"`
	Pages []string `json:"pages,omitempty"`
	Files []string `json:"files,omitempty"`
	// Opt-in extras; repeat the field for more than one. `outputs`: `run` adds `outputs` (the answer with its citations, its turn and its scores) to its reply, and `run/stream` sends one `citation` event per citation and then one `output` event just before the final `completion`. Without `include`, the reply and the events are exactly as before.
	Include []IncludeOption `json:"include,omitempty"`
}

// BodySendRunStream represents the Body_sendRunStream type.
type BodySendRunStream struct {
	UserMessage *string `json:"user_message,omitempty"`
	TimeoutSeconds *int64 `json:"timeout_seconds,omitempty"`
	IncludeThinking *bool `json:"include_thinking,omitempty"`
	IncludeToolActivity *bool `json:"include_tool_activity,omitempty"`
	StreamDeltas *bool `json:"stream_deltas,omitempty"`
	Pages []string `json:"pages,omitempty"`
	Files []string `json:"files,omitempty"`
	// Opt-in extras; repeat the field for more than one. `outputs`: `run` adds `outputs` (the answer with its citations, its turn and its scores) to its reply, and `run/stream` sends one `citation` event per citation and then one `output` event just before the final `completion`. Without `include`, the reply and the events are exactly as before.
	Include []IncludeOption `json:"include,omitempty"`
}

// BoundingBox represents the BoundingBox type.
type BoundingBox struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	Width float64 `json:"width"`
	Height float64 `json:"height"`
	Page int64 `json:"page"`
}

// CallToAction An action the user can take.
type CallToAction struct {
	Label string `json:"label"`
	Action string `json:"action"`
	// max_iterations_per_user_message and/or message_wait_timeout_seconds
	ActionData map[string]interface{} `json:"action_data,omitempty"`
}

// ChatMessageRequest Request body for chat message endpoints.
type ChatMessageRequest struct {
	// The user's chat message
	UserMessage string `json:"user_message"`
	// Maximum time to wait for response (seconds)
	TimeoutSeconds *int64 `json:"timeout_seconds,omitempty"`
	// Whether to include thinking content in response
	IncludeThinking *bool `json:"include_thinking,omitempty"`
	// Whether to include tool call/result activity
	IncludeToolActivity *bool `json:"include_tool_activity,omitempty"`
}

// ChatMessageResponse Response from the non-streaming chat endpoint.
type ChatMessageResponse struct {
	// Unique ID for this message exchange
	SignalId string `json:"signal_id"`
	// The structured response
	Response ChatResponse `json:"response"`
	// The assistant response in text-format
	AssistantResponse string `json:"assistant_response"`
	// Tool calls made during response generation
	ToolActivity []ToolActivity `json:"tool_activity,omitempty"`
	// LLM thinking/reasoning content
	Thinking *string `json:"thinking,omitempty"`
	// Token usage statistics
	TokenUsage map[string]int64 `json:"token_usage,omitempty"`
}

// ChatResponse The structured chat response.
type ChatResponse struct {
	Message *string `json:"message,omitempty"`
	Sources []Source `json:"sources,omitempty"`
	FollowUpQuestions []string `json:"follow_up_questions,omitempty"`
	CallToActions []CallToAction `json:"call_to_actions,omitempty"`
	Artifacts []Artifact `json:"artifacts,omitempty"`
}

// Citation One numbered source of an answer. Fields the agent did not record are absent, not null.
type Citation struct {
	// The number the answer text uses: `[n]`
	N int64 `json:"n"`
	// `document` or `table` (a data query). An open set.
	Kind string `json:"kind"`
	Title *string `json:"title,omitempty"`
	Url *string `json:"url,omitempty"`
	// The cited passage, or for a table the rows' summary
	Snippet *string `json:"snippet,omitempty"`
	DatasourceId *string `json:"datasource_id,omitempty"`
	DataElementId *string `json:"data_element_id,omitempty"`
	OriginalFilename *string `json:"original_filename,omitempty"`
	PageNumber *int64 `json:"page_number,omitempty"`
	SectionHeadings []string `json:"section_headings,omitempty"`
	RelevanceScore *float64 `json:"relevance_score,omitempty"`
	ToolName *string `json:"tool_name,omitempty"`
	// The cited chunk of the document
	ChunkId *string `json:"chunk_id,omitempty"`
	// Element types in the chunk, such as text or table
	ItemLabels []string `json:"item_labels,omitempty"`
	// Where the chunk is on its pages
	Regions []CitationRegion `json:"regions,omitempty"`
	// The tables a data query read
	Tables []string `json:"tables,omitempty"`
}

// CitationRegion One box of the cited passage on a page, in PDF points (Docling coordinates).
type CitationRegion struct {
	Page int64 `json:"page"`
	L float64 `json:"l"`
	T float64 `json:"t"`
	R float64 `json:"r"`
	B float64 `json:"b"`
	// `BOTTOMLEFT` or `TOPLEFT`
	CoordOrigin *string `json:"coord_origin,omitempty"`
}

// CloudStorageConnector Retired: a direct bucket connection. Use an integration instead.
type CloudStorageConnector struct {
	// Cloud storage provider
	Provider string `json:"provider"`
	// Bucket name
	Bucket string `json:"bucket"`
	// Key prefix to scope the datasource
	Prefix *string `json:"prefix,omitempty"`
	// AWS IAM role ARN (S3 only)
	RoleArn *string `json:"role_arn,omitempty"`
	// AWS region (S3 only)
	Region *string `json:"region,omitempty"`
}

// CloudStorageConnectorProvider represents the possible values for provider.
type CloudStorageConnectorProvider string

const (
	CloudStorageConnectorProviderS3 CloudStorageConnectorProvider = "s3"
	CloudStorageConnectorProviderGcs CloudStorageConnectorProvider = "gcs"
)

// CloudStorageConnectorSummary Public-facing summary of a cloud storage connector. Omits bucket/prefix/role/region.
type CloudStorageConnectorSummary struct {
	// Cloud storage provider
	Provider string `json:"provider"`
}

// CloudStorageConnectorSummaryProvider represents the possible values for provider.
type CloudStorageConnectorSummaryProvider string

const (
	CloudStorageConnectorSummaryProviderS3 CloudStorageConnectorSummaryProvider = "s3"
	CloudStorageConnectorSummaryProviderGcs CloudStorageConnectorSummaryProvider = "gcs"
)

// ConfidenceScoringModule A confidence scoring module available in this environment.
type ConfidenceScoringModule struct {
	// Module name, as used in an agent's or a unified batch definition's `confidence_configs`.
	Name string `json:"name"`
	// What the module scores.
	Description *string `json:"description,omitempty"`
	// Whether a unified batch definition can enable this module, and which files it then scores: 'extract' = unstructured files (documents), 'transform' = structured files (spreadsheets, CSV, JSON, Parquet). Null = the module is for agents only.
	UnifiedBatchRoute *string `json:"unified_batch_route,omitempty"`
}

// ConfigResponse A named, reusable settings bundle under an integration.
type ConfigResponse struct {
	// Config id — pass as `config_id` when creating a datasource
	Id string `json:"id"`
	// Integration this config belongs to
	IntegrationId string `json:"integration_id"`
	// Label for this settings bundle
	Name string `json:"name"`
	// What this config is for
	Description *string `json:"description,omitempty"`
	// Non-secret settings
	Config map[string]interface{} `json:"config,omitempty"`
	// Streams allowed for datasources built on this config — null means unrestricted
	Streams []AllowedStream `json:"streams,omitempty"`
	// Whether this is the integration's default config
	IsDefault *bool `json:"is_default,omitempty"`
	// Projects granted access to this config — empty means org-wide
	Projects []string `json:"projects,omitempty"`
	CreatedAt *time.Time `json:"created_at,omitempty"`
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
}

// ConnectorConfig Datasource connection configuration. Omit it entirely for a file-upload datasource.
//
// 
// 'integration' is the one type for every integration-backed source (databases, SaaS apps, web crawls and so on).
// Which connector it uses comes from the integration itself, so the set of sources is not fixed here.
// 'file_upload' is a datasource whose files are uploaded to Meibel.
// 'cloud_storage' is retired and returns 422: connect a bucket through an integration set up in the dashboard.
type ConnectorConfig struct {
	// Connector type — 'integration' → set `integration` (the integration decides the source); 'cloud_storage' → retired, returns 422 (use an integration); 'file_upload' → no other fields, files are uploaded to the datasource. On update, this switches the datasource to that type while it has no data elements
	Type string `json:"type"`
	// Retired. Sending it returns 422: connect a bucket through an integration instead
	CloudStorage *CloudStorageConnector `json:"cloud_storage,omitempty"`
	Integration *IntegrationConnector `json:"integration,omitempty"`
}

// ConnectorConfigType represents the possible values for type.
type ConnectorConfigType string

const (
	ConnectorConfigTypeCloudStorage ConnectorConfigType = "cloud_storage"
	ConnectorConfigTypeIntegration ConnectorConfigType = "integration"
	ConnectorConfigTypeFileUpload ConnectorConfigType = "file_upload"
)

// ConnectorSummary Public-facing connector summary returned on datasource reads. Strips infra details that
//
// customers configured on create and don't need echoed back (bucket names, IAM ARNs, regions,
// database hosts, etc.).
type ConnectorSummary struct {
	// Connector type
	Type string `json:"type"`
	CloudStorage *CloudStorageConnectorSummary `json:"cloud_storage,omitempty"`
	WebCrawl *WebCrawlConnector `json:"web_crawl,omitempty"`
	Integration *IntegrationConnectorSummary `json:"integration,omitempty"`
}

// ConnectorSummaryType represents the possible values for type.
type ConnectorSummaryType string

const (
	ConnectorSummaryTypeDatabase ConnectorSummaryType = "database"
	ConnectorSummaryTypeCloudStorage ConnectorSummaryType = "cloud_storage"
	ConnectorSummaryTypeWebCrawl ConnectorSummaryType = "web_crawl"
	ConnectorSummaryTypeIntegration ConnectorSummaryType = "integration"
	ConnectorSummaryTypeFileUpload ConnectorSummaryType = "file_upload"
)

// CreateAgentArtifactRequest Request model for creating a new agent artifact.
type CreateAgentArtifactRequest struct {
	// Human-readable name of the artifact (letters, numbers, and spaces only). Converted to kebab-case internally.
	DisplayName string `json:"display_name"`
	// Artifact type (json, markdown, csv, yaml, text, html, pdf)
	Type ArtifactType `json:"type"`
	// Description of the artifact
	Description *string `json:"description,omitempty"`
	// Whether agent must produce this artifact
	Required *bool `json:"required,omitempty"`
	// Schema definition
	SchemaDef map[string]interface{} `json:"schema_def"`
	// Maximum artifact size in bytes
	MaxSizeBytes *int64 `json:"max_size_bytes,omitempty"`
	// Storage strategy (inline, gcs, auto)
	StorageStrategy *ArtifactStorageStrategy `json:"storage_strategy,omitempty"`
	AdditionalProperties map[string]interface{} `json:"additional_properties,omitempty"`
}

// CreateAgentDefinitionRequest Request model for creating a new agent definition.
type CreateAgentDefinitionRequest struct {
	// Human-readable name of the agent (letters, numbers, and spaces only). Converted to kebab-case internally.
	DisplayName string `json:"display_name"`
	// System prompt/instructions for the agent
	Instructions string `json:"instructions"`
	// Agent type
	Type *string `json:"type,omitempty"`
	// Description of the agent
	Description *string `json:"description,omitempty"`
	// LLM model to use
	LlmModel *string `json:"llm_model,omitempty"`
	// LLM provider name (e.g. Anthropic, OpenAI)
	LlmModelProvider *string `json:"llm_model_provider,omitempty"`
	// List of fallback models
	FallbackModels []string `json:"fallback_models,omitempty"`
	// Datasource IDs the agent has access to
	Datasources []string `json:"datasources,omitempty"`
	// Tools configuration
	Tools []AgentToolDefinition `json:"tools,omitempty"`
	// Catalog URNs of artifacts the agent produces
	Artifacts []string `json:"artifacts,omitempty"`
	// Confidence scoring module names to apply during execution
	ConfidenceConfigs []string `json:"confidence_configs,omitempty"`
	// LLM temperature
	Temperature interface{} `json:"temperature,omitempty"`
	// Maximum tokens in response
	MaxTokens *int64 `json:"max_tokens,omitempty"`
	// Tags for categorization
	Tags []string `json:"tags,omitempty"`
	// UI icon identifier
	Icon *string `json:"icon,omitempty"`
	// Inline execution policy constraints (datasources, tools)
	ExecutionPolicy *ExecutionPolicy `json:"execution_policy,omitempty"`
	// IDs of stored ExecutionPolicies to compose
	ExecutionPolicyIds []string `json:"execution_policy_ids,omitempty"`
	// Meibel-managed tags for internal distinctions. Write-once at create; immutable afterward. Not editable via update.
	SystemTags []string `json:"system_tags,omitempty"`
	AdditionalProperties map[string]interface{} `json:"additional_properties,omitempty"`
}

// TemperatureFloat64 returns Temperature as a float64; ok is false when it is unset.
func (m CreateAgentDefinitionRequest) TemperatureFloat64() (value float64, ok bool) {
	return NumberAsFloat64(m.Temperature)
}

// CreateAgentDeploymentRequest represents the CreateAgentDeploymentRequest type.
type CreateAgentDeploymentRequest struct {
	// 1-63 lowercase letters, digits or hyphens; unique among the agent's deployments.
	Name string `json:"name"`
	// The version to run.
	VersionId string `json:"version_id"`
	Description *string `json:"description,omitempty"`
	// max_iterations_per_user_message and/or message_wait_timeout_seconds for new sessions.
	SessionDefaults map[string]interface{} `json:"session_defaults,omitempty"`
	// Stored policies composed into every session.
	ExecutionPolicyIds []string `json:"execution_policy_ids,omitempty"`
	// An inline policy composed into every session.
	ExecutionPolicy map[string]interface{} `json:"execution_policy,omitempty"`
	ChangeNote *string `json:"change_note,omitempty"`
}

// CreateAgentResponse represents the CreateAgentResponse type.
type CreateAgentResponse struct {
	Id string `json:"id"`
	Name string `json:"name"`
	DisplayName string `json:"display_name"`
	Version string `json:"version"`
	// The agent's permanent id, the same across all its versions (`id` is this version's id). Use it with the `/agents/{agent_id}` routes. Null for an agent saved before permanent ids.
	AgentId *string `json:"agent_id,omitempty"`
}

// CreateArtifactSchemaResponse represents the CreateArtifactSchemaResponse type.
type CreateArtifactSchemaResponse struct {
	Id string `json:"id"`
	Name string `json:"name"`
	DisplayName string `json:"display_name"`
	Version string `json:"version"`
}

// CreateBatchDefinitionRequest Create a new BatchDefinition lineage.
type CreateBatchDefinitionRequest struct {
	// Free-form display label (non-unique within tenant)
	Name string `json:"name"`
	// Agent version ID; resolved and pinned at creation time. Required for 'extract'/'transform'; not allowed for 'unified' (Meibel creates the agents).
	AgentId string `json:"agent_id,omitempty"`
	// Datasource holding the input Data Elements
	InputDatasourceId string `json:"input_datasource_id"`
	Filters *BatchDefinitionFilters `json:"filters,omitempty"`
	// Pinned output sink. NULL = workflow auto-creates per execution.
	OutputDatasourceId *string `json:"output_datasource_id,omitempty"`
	UserMessage *string `json:"user_message,omitempty"`
	Concurrency *int64 `json:"concurrency,omitempty"`
	RetryLimit *int64 `json:"retry_limit,omitempty"`
	Description *string `json:"description,omitempty"`
	// Inline execution policy constraints (datasources, tools)
	ExecutionPolicy *ExecutionPolicy `json:"execution_policy,omitempty"`
	// IDs of stored ExecutionPolicies to compose
	ExecutionPolicyIds []string `json:"execution_policy_ids,omitempty"`
	// 'extract': the agent's artifacts are written per item. 'transform': a transform tool writes the output file per item. 'unified': Meibel creates an extract agent and a transform agent from `artifact_urn` (+ `guidance_prompt`), and each file goes to one of them by type.
	Mode *string `json:"mode,omitempty"`
	// 'extract' and 'transform' modes only: time limit for one attempt at the whole item, in seconds (60-21600). Null = the default (24 hours). Unified definitions use attempt_timeout_seconds instead; item_timeout_seconds on a unified definition is a 422.
	ItemTimeoutSeconds *int64 `json:"item_timeout_seconds,omitempty"`
	// Unified mode only. Time limit for one attempt of one unit: the whole file for a single-file item, one sheet for a workbook. The same limit applies to items and sheets, and each retry is a new attempt with its own limit. Default 86,400 s (1 day). Replaces item_timeout_seconds on unified definitions. In seconds (60-604800); null = the default.
	AttemptTimeoutSeconds *int64 `json:"attempt_timeout_seconds,omitempty"`
	// Unified mode only (required): URN of the target artifact. The artifact describes ONE record. Each output file (one per input file) is a list of records: 0, 1 or N, always a list. If the artifact's top level is already an array, its `items` is used as the record and the create/update response carries a warning.
	ArtifactUrn *string `json:"artifact_urn,omitempty"`
	// Unified mode only (optional): extraction-specific instructions given to both agents.
	GuidancePrompt *string `json:"guidance_prompt,omitempty"`
	// Unified mode only. Trigger: an item (input file) yields no usable records (the run was clean but produced zero records, or every field of every record is empty). When true (default): the item fails, with a fatal 'no_records_extracted' issue, or 'empty_input' when every sheet of the file is blank. When false: the item succeeds with an 'empty_output' / 'empty_input' warning. Omitted = true.
	FailItemOnNoRecords *bool `json:"fail_item_on_no_records,omitempty"`
	// Unified mode only. Trigger: a non-blank sheet of a structured file yields no usable records. When true: the item fails with a fatal 'no_records_extracted' issue naming the sheet. When false (default): the item carries a per-sheet warning instead. Blank sheets never fail an item on their own. Omitted = false.
	FailItemOnSubItemNoRecords *bool `json:"fail_item_on_sub_item_no_records,omitempty"`
	// Unified mode only. Trigger: a sheet of a workbook fails (any 'process_failed' cause). When true (default, the behaviour before this setting existed): the item fails and the other sheets' outputs are removed. When false: the other sheets' outputs are kept and the item succeeds; the failed sheet is reported as a sheet-level error (code 'sub_item_failed', severity 'error', with the sheet name and its error message). If every sheet fails, the item fails either way. Omitted = true.
	FailItemOnSubItemError *bool `json:"fail_item_on_sub_item_error,omitempty"`
	// Unified mode only, and only for structured inputs (CSV, TSV, JSON, JSONL, XLSX, XLS, Parquet: the files that go to the transform agent). Trigger: a source row that the extraction treats as a record has no value in the source for one of the artifact's required fields. When true (default, the behaviour before this setting existed): the sheet or file holding that row fails (a failed sheet is then handled by fail_item_on_sub_item_error). When false: such rows are left out of the output and listed for review (an audit file next to the output and a 'source_missing_required_values' warning). A required value that is present in the source but missing from the output is always an error, whatever this setting. On unstructured inputs (PDFs and other files that go to the extract agent) a missing required value is always a failure; this setting does not apply to them. Omitted = true.
	FailOnSourceMissingRequiredValues *bool `json:"fail_on_source_missing_required_values,omitempty"`
	// Unified mode only. Trigger: a workbook has hidden or very-hidden sheets. When true (default): those sheets are skipped (not transformed, no output file) and the item carries a 'hidden_sub_items_skipped' warning (category 'input', severity 'info') listing them. When false: hidden sheets are transformed like visible ones. Omitted = true.
	SkipHiddenSubItems *bool `json:"skip_hidden_sub_items,omitempty"`
	// Unified mode only. Confidence scoring modules run on this definition's items, by module name, like an agent's `confidence_configs`. A unified definition can run 'artifact_extraction_quality' (scores the records extracted from unstructured files) and 'field_extraction_quality' (scores the output of structured files); each module scores only the files it applies to. `[]` = no confidence scoring. The list of confidence scoring modules says which ones an environment has and, in `unified_batch_route`, which files each one scores in a unified batch. Omitted = no confidence scoring, as on agents.
	ConfidenceConfigs []string `json:"confidence_configs,omitempty"`
	// Deprecated: removed from the API; ignored and not sent. Scheduled batch definitions were removed.
	RecurrenceCron *string `json:"-"`
}

// CreateBatchDefinitionResponse Compact post-create payload mirroring CreateAgentDefinitionResponse.
type CreateBatchDefinitionResponse struct {
	Id string `json:"id"`
	CatalogUrn string `json:"catalog_urn"`
	Name string `json:"name"`
	Version string `json:"version"`
	// Unified mode: id of the extract agent version Meibel created (handles unstructured files); null for other modes.
	ExtractAgentId *string `json:"extract_agent_id,omitempty"`
	// Unified mode: id of the transform agent version Meibel created (handles structured files); null for other modes.
	TransformAgentId *string `json:"transform_agent_id,omitempty"`
	// Non-blocking warnings about the definition. Any mode: concurrency is above the organization's batch concurrency limit (the batch will run at most that many items at once). Unified mode also: the output datasource is the input datasource, or the target artifact is already a list.
	Warnings []string `json:"warnings,omitempty"`
}

// CreateBatchExecutionRequest Legacy request body for `POST /batch-executions`, kept for compatibility. Prefer executing a batch definition.
type CreateBatchExecutionRequest struct {
	BatchSpecJson LegacyBatchSpecJson `json:"batch_spec_json"`
}

// CreateDatasourceRequest Body for creating a new datasource.
type CreateDatasourceRequest struct {
	// Human-readable datasource name
	Name string `json:"name"`
	// What this datasource contains
	Description *string `json:"description,omitempty"`
	// Connection configuration — omit for file-upload datasources
	Connector *ConnectorConfig `json:"connector,omitempty"`
	// Optional metadata extraction config to apply after creation
	MetadataConfig *MetadataConfigRequest `json:"metadata_config,omitempty"`
	// Parse priority for this datasource's ingests. Defaults to 'standard'
	ParsePriority *ParsePriority `json:"parse_priority,omitempty"`
	// How often to re-sync: 'manual', 'hourly', 'daily', 'weekly', 'monthly', or a 5-field cron expression (minute hour day-of-month month day-of-week, e.g. '0 6 * * 1' for Mondays at 06:00). The daily, weekly and monthly keywords run at the time of this request; use cron to pick the time. Defaults to 'manual'
	SyncSchedule *string `json:"sync_schedule,omitempty"`
}

// CreateExecutionPolicyRequest CreateExecutionPolicyRequest
type CreateExecutionPolicyRequest struct {
	// Policy name (unique within tenant)
	Name string `json:"name"`
	// Human-readable description
	Description *string `json:"description,omitempty"`
	// ExecutionPolicy payload (datasources, tools)
	ExecutionPolicy ExecutionPolicy `json:"execution_policy"`
}

// CreateSessionRequest represents the CreateSessionRequest type.
type CreateSessionRequest struct {
	// Run this deployment of the agent, by name. With an agent's permanent id, name a `deployment` or a `version` (one of the two is required). With a version id it is refused (422).
	Deployment *string `json:"deployment,omitempty"`
	// Run this version of the agent: its id, its number, or "latest" (the newest saved version). With an agent's permanent id, name a `version` or a `deployment` (one of the two is required). With a version id it is refused (422).
	Version *string `json:"version,omitempty"`
	Prompt *string `json:"prompt,omitempty"`
	InitialContext map[string]interface{} `json:"initial_context,omitempty"`
	MaxIterationsPerUserMessage *int64 `json:"max_iterations_per_user_message,omitempty"`
	MessageWaitTimeoutSeconds *int64 `json:"message_wait_timeout_seconds,omitempty"`
	// IDs of stored ExecutionPolicies to compose into this session.
	ExecutionPolicyIds []string `json:"execution_policy_ids,omitempty"`
	// Inline session-level access constraints (hardrails). Controls which datasources and tools the agent can use, and what data is accessible within each. Composed with any stored policies referenced by execution_policy_ids.
	ExecutionPolicy *ExecutionPolicy `json:"execution_policy,omitempty"`
}

// CreateSessionResponse represents the CreateSessionResponse type.
type CreateSessionResponse struct {
	SessionId string `json:"session_id"`
}

// DataElementListResponse Paginated list of data elements.
type DataElementListResponse struct {
	// Page of data elements
	Items []DataElementResponse `json:"items"`
	// Pass to the next request as `cursor` to fetch the next page. Null when there are no more pages
	NextCursor *string `json:"next_cursor,omitempty"`
	// True if more pages are available
	HasNext *bool `json:"has_next,omitempty"`
}

// DataElementResponse A single data element on a datasource.
type DataElementResponse struct {
	// Unique data element ID
	Id string `json:"id"`
	// ID of the datasource this element belongs to
	DatasourceId string `json:"datasource_id"`
	// Data element name
	Name string `json:"name"`
	// Human-authored description
	Description *string `json:"description,omitempty"`
	// MIME type of the underlying content
	MediaType *string `json:"media_type,omitempty"`
	// Arbitrary metadata key-value pairs
	Metadata map[string]interface{} `json:"metadata,omitempty"`
	// ISO 8601 creation timestamp
	CreatedAt *string `json:"created_at,omitempty"`
	// ISO 8601 last-update timestamp
	UpdatedAt *string `json:"updated_at,omitempty"`
	// Path of the file within the datasource
	Path *string `json:"path,omitempty"`
	// Size of the file in bytes, as discovered in storage
	Size *int64 `json:"size,omitempty"`
	// The processing stage the file last reached: `discovery`, `parsing` or `ingestion`. An open set: new stages may be added, so treat an unknown value as a stage you do not track
	Stage *string `json:"stage,omitempty"`
	// How the file fared in that stage: `in_progress`, `complete`, `failed` or `partial`. An open set, like `stage`
	StageStatus *string `json:"stage_status,omitempty"`
	// Why the stage failed or was partial, when it did
	StageReason *string `json:"stage_reason,omitempty"`
	// True when the file changed in storage after it was last processed, so its content is out of date until the next ingest
	IsStale *bool `json:"is_stale,omitempty"`
}

// DataElementSearchRequest Body for searching data elements on a datasource.
type DataElementSearchRequest struct {
	// Regex pattern to filter by name
	RegexFilter *string `json:"regex_filter,omitempty"`
	// Filter by MIME types
	MediaTypeFilters []string `json:"media_type_filters,omitempty"`
	// Only files whose last stage is one of these: `discovery`, `parsing`, `ingestion`
	Stage []string `json:"stage,omitempty"`
	// Only files whose stage status is one of these: `in_progress`, `complete`, `failed`, `partial`. With `stage`, both must match: `stage=[parsing]` and `stage_status=[failed]` finds the files that failed to parse
	StageStatus []string `json:"stage_status,omitempty"`
}

// DatasourceListResponse List of datasources visible to the caller.
type DatasourceListResponse struct {
	// Datasources in the caller's project
	Datasources []DatasourceResponse `json:"datasources"`
	// Only when paging with `page_size` or `page_cursor`: pass to the next request as `page_cursor` to fetch the next page. Null when there are no more pages
	NextCursor *string `json:"next_cursor,omitempty"`
}

// DatasourceResponse A datasource with its latest sync/ingest state and (optionally) table details.
type DatasourceResponse struct {
	// Unique datasource ID
	Id string `json:"id"`
	// Human-readable datasource name
	Name string `json:"name"`
	// What this datasource contains
	Description string `json:"description"`
	// Parse priority for this datasource's ingests
	ParsePriority *ParsePriority `json:"parse_priority,omitempty"`
	// Connection configuration (summary — infra details like buckets, roles, and hosts are not echoed back)
	Connector ConnectorSummary `json:"connector"`
	// ISO 8601 creation timestamp
	CreatedAt string `json:"created_at"`
	// ISO 8601 last-update timestamp
	UpdatedAt string `json:"updated_at"`
	// The sync schedule: 'manual' or the cron expression it runs on. Send it back as `sync_schedule` to keep it
	SyncSchedule *string `json:"sync_schedule,omitempty"`
	// The schedule in plain words: Manual, Hourly, Daily, Weekly, Monthly or Custom
	SyncScheduleLabel *string `json:"sync_schedule_label,omitempty"`
	// ISO 8601 timestamp of the most recent ingest run
	LastSyncAt *string `json:"last_sync_at,omitempty"`
	// Status of the most recent ingest run (e.g. 'completed', 'failed')
	LastSyncStatus *string `json:"last_sync_status,omitempty"`
	// Total number of files ingested across all runs
	TotalIngestedFiles *int64 `json:"total_ingested_files,omitempty"`
	// Current metadata extraction configuration
	MetadataConfig *MetadataConfigResponse `json:"metadata_config,omitempty"`
	// File counts for the datasource
	Files *FilesSummaryResponse `json:"files,omitempty"`
	// Per-method counts from the latest ingest run
	IngestCounts *IngestCountsResponse `json:"ingest_counts,omitempty"`
	// Tables discovered on a structured datasource — only populated when include_tables=true
	Tables []TableSummaryResponse `json:"tables,omitempty"`
}

// DatasourceView Access controls for a single datasource.  Each datasource can be entirely disabled, or selectively constrained via TAG (SQL) and/or RAG (vector search) filters. Keyed by datasource_id in ``ExecutionPolicy.datasources``.
type DatasourceView struct {
	// When true, the datasource is entirely inaccessible for this session. All queries against it will be blocked.
	Disabled *bool `json:"disabled,omitempty"`
	// TAG (SQL/database) constraints. Controls table/row access and column redaction.
	Tables *TagConstraints `json:"tables,omitempty"`
	// RAG (vector search) constraints. Controls which documents can be retrieved.
	Documents *RagConstraints `json:"documents,omitempty"`
}

// DeepTransformJob represents the DeepTransformJob type.
type DeepTransformJob struct {
	// Deep-transform job id
	JobId string `json:"job_id"`
	// queued | running | succeeded | failed
	Status string `json:"status"`
	// Names of the artifacts available for download once the job succeeds
	Artifacts []string `json:"artifacts,omitempty"`
	// Run metrics (timing, counts)
	Metrics *DeepTransformMetrics `json:"metrics,omitempty"`
	// Extraction quality (AEQ) summary
	Aeq map[string]interface{} `json:"aeq,omitempty"`
	// Failure reason when status is failed
	Error *string `json:"error,omitempty"`
}

// DeepTransformJobList represents the DeepTransformJobList type.
type DeepTransformJobList struct {
	// The customer's deep-transform jobs, newest first
	Jobs []DeepTransformJob `json:"jobs,omitempty"`
	// Applied page size
	Limit int64 `json:"limit"`
	// Applied offset
	Offset int64 `json:"offset"`
	// Offset for the next page, or null when this was the last page
	NextOffset *int64 `json:"next_offset,omitempty"`
}

// DeepTransformMetrics Public run metrics. Mirrors heron's RunMetrics minus internal cost fields (`cost_*_usd`),
//
// which are dropped: Pydantic ignores unknown keys, so any cost field heron sends is discarded.
type DeepTransformMetrics struct {
	// Total wall-clock time of the run
	WallMs *int64 `json:"wall_ms,omitempty"`
	// Minimum achievable time given dependencies
	FloorMs *int64 `json:"floor_ms,omitempty"`
	// Peak concurrent LLM calls
	LlmConcurrencyPeak *int64 `json:"llm_concurrency_peak,omitempty"`
	// Fraction of entities resolved to an identity
	IdentityResolutionRate *float64 `json:"identity_resolution_rate,omitempty"`
	// Entities with no incoming references
	OrphanCount *int64 `json:"orphan_count,omitempty"`
	// Edges pointing at a missing entity
	DanglingEdgeCount *int64 `json:"dangling_edge_count,omitempty"`
	// Entities split across fragments
	FragmentedCount *int64 `json:"fragmented_count,omitempty"`
	// Scalar conflicts shipped un-arbitrated (DEGRADED resolution)
	ScalarConflictsUnresolved *int64 `json:"scalar_conflicts_unresolved,omitempty"`
	// Entities not covered by the extraction
	UncoveredEntityCount *int64 `json:"uncovered_entity_count,omitempty"`
	// Work units that failed during the run
	FailedUnitCount *int64 `json:"failed_unit_count,omitempty"`
}

// DocumentChild Child document from container (ZIP/TAR/EML).
type DocumentChild struct {
	JobId string `json:"job_id"`
	Filename string `json:"filename"`
	Status string `json:"status"`
	MediaType string `json:"media_type"`
}

// DocumentElement A structural element in a parsed document.
type DocumentElement struct {
	// heading | paragraph | table | list_item | image | code_block | ...
	Type string `json:"type"`
	Text *string `json:"text,omitempty"`
	// Heading level (1-6)
	Level *int64 `json:"level,omitempty"`
	Table *Table `json:"table,omitempty"`
	Bbox *BoundingBox `json:"bbox,omitempty"`
	Confidence *float64 `json:"confidence,omitempty"`
	Page *int64 `json:"page,omitempty"`
}

// DocumentStatus Returned from GET /documents/{job_id}.
type DocumentStatus struct {
	JobId string `json:"job_id"`
	// queued | processing | completed | failed
	Status string `json:"status"`
	// meibel | markdown | docling
	Format string `json:"format"`
	Pages *int64 `json:"pages,omitempty"`
	Elements *int64 `json:"elements,omitempty"`
	Tables *int64 `json:"tables,omitempty"`
	Confidence *float64 `json:"confidence,omitempty"`
	ProcessingTimeMs *int64 `json:"processing_time_ms,omitempty"`
	Error *string `json:"error,omitempty"`
}

// DownloadJobRequest Body for creating a download job. Omit both fields to download all files.
type DownloadJobRequest struct {
	// Content to include: files, parsed_content, or files_and_parsed_content
	Content *string `json:"content,omitempty"`
	// Specific data element IDs to include
	DataElementIds []string `json:"data_element_ids,omitempty"`
}

// DownloadJobResponse Result of creating a download job.
type DownloadJobResponse struct {
	// Identifier for the job — use with the status_url to track progress
	JobId string `json:"job_id"`
	// Current job status
	Status string `json:"status"`
	// Stream progress events from this SSE URL
	StatusUrl string `json:"status_url"`
}

// ExecuteBatchDefinitionRequest Optional request body for executing a BatchDefinition with execution policy.
type ExecuteBatchDefinitionRequest struct {
	// IDs of stored ExecutionPolicies to compose
	ExecutionPolicyIds []string `json:"execution_policy_ids,omitempty"`
	// Inline execution policy (composed with stored policies if both provided)
	ExecutionPolicy *ExecutionPolicy `json:"execution_policy,omitempty"`
	// 'extract' and 'transform' definitions only: per-run override of the definition's item_timeout_seconds (seconds, 60-21600). A 422 on a unified definition, which uses attempt_timeout_seconds.
	ItemTimeoutSeconds *int64 `json:"item_timeout_seconds,omitempty"`
}

// ExecuteBatchDefinitionResponse ExecuteBatchDefinitionResponse
type ExecuteBatchDefinitionResponse struct {
	ExecutionId string `json:"execution_id"`
	WorkflowId string `json:"workflow_id"`
	// Non-blocking warnings about this run, e.g. the definition's concurrency is above the organization's batch concurrency limit, so the batch runs at most that many items at once (fewer while the organization's other batches are running).
	Warnings []string `json:"warnings,omitempty"`
}

// ExecutionPolicy Session-level access constraints (hardrails) for data and tools.  Controls what data an agent session can access and what tools it can use. Constraints are enforced by the platform at runtime — the agent cannot bypass them.  The authored document has two sections, ``datasources`` and ``mcp_servers``. Every tool is addressed under whatever provides it: datasource tools under their datasource, everything else under its MCP server. There is no top-level ``tools`` section. A policy that has one is rejected rather than ignored, so it cannot load silently without its tool constraints.  Multiple policies can be composed: stored policies (by ID) and/or an inline policy are structurally merged. Overlapping datasource, server or tool entries are combined with ``$and`` (intersection semantics).  All filter fields use $-prefixed constraint operators. Plain values are automatically normalized to ``{"$eq": value}``.
type ExecutionPolicy struct {
	// Per-datasource access controls, keyed by datasource_id. Each entry can disable the datasource entirely or apply TAG/RAG filters to restrict which data is accessible.
	Datasources map[string]DatasourceView `json:"datasources,omitempty"`
	// Server-wide access controls for MCP tools, keyed by the spec entry name that provides them. The 'global' entry applies to every tool the server exposes, including tools discovered after the policy was written. Resolved into per-tool entries before enforcement.
	McpServers map[string]McpServerConfig `json:"mcp_servers,omitempty"`
	// Deprecated: removed from the API; ignored and not sent. Per-tool access controls moved to mcp_servers.<server>.tools.
	Tools map[string]ToolConfig `json:"-"`
}

// ExecutionPolicyResponse ExecutionPolicyResponse
type ExecutionPolicyResponse struct {
	Id string `json:"id"`
	CustomerId string `json:"customer_id"`
	ProjectId string `json:"project_id"`
	Name string `json:"name"`
	Description *string `json:"description,omitempty"`
	ExecutionPolicy ExecutionPolicy `json:"execution_policy"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// FailedFile A file of an upload that was not stored.
type FailedFile struct {
	// Name of the file as it was uploaded
	Filename string `json:"filename"`
	// Why the file was not stored
	Error *string `json:"error,omitempty"`
}

// FieldSummary represents the FieldSummary type.
type FieldSummary struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

// FileParseCompleteInfo FileParseCompleteInfo
type FileParseCompleteInfo struct {
	Status string `json:"status"`
	Error *string `json:"error,omitempty"`
	BboxCount int64 `json:"bbox_count"`
	PageCount int64 `json:"page_count"`
	ContentType string `json:"content_type"`
	Timestamp string `json:"timestamp"`
}

// FileParseEntry FileParseEntry
type FileParseEntry struct {
	FileId string `json:"file_id"`
	Filename string `json:"filename"`
	ParseStart FileParseStartInfo `json:"parse_start"`
	ParseComplete FileParseCompleteInfo `json:"parse_complete"`
}

// FileParseStartInfo FileParseStartInfo
type FileParseStartInfo struct {
	Attempt int64 `json:"attempt"`
	Timestamp string `json:"timestamp"`
}

// FileUploadSyncResponse Result of a synchronous upload — waits until files are persisted, optionally triggers ingest, and returns the resulting content listing.
type FileUploadSyncResponse struct {
	// ID of the datasource the files were uploaded to
	DatasourceId string `json:"datasource_id"`
	// Content items present on the datasource after the upload completes
	Items []ContentItem `json:"items"`
	// Set when the listing is truncated — pass to GET /datasources/{id}/content to fetch the rest
	ContinuationToken *string `json:"continuation_token,omitempty"`
	// URL to poll for ingest status. Only set when `trigger_ingest=true` was supplied
	IngestUrl *string `json:"ingest_url,omitempty"`
	// Identifier of this upload — read its per-file results again at GET /datasources/{id}/uploads/{upload_id}
	UploadId *string `json:"upload_id,omitempty"`
	// Files of this upload that were not stored, with the reason. Empty when every file was stored
	FailedFiles []FailedFile `json:"failed_files,omitempty"`
}

// FilesSummaryResponse File-count summary across the datasource's content.
type FilesSummaryResponse struct {
	// Total files currently tracked on the datasource
	Total int64 `json:"total"`
	// Files that have been removed since the last ingest
	Deleted *int64 `json:"deleted,omitempty"`
}

// GetBatchDefinitionsResponse GetBatchDefinitionsResponse
type GetBatchDefinitionsResponse struct {
	Data []BatchDefinitionResponse `json:"data"`
	Pagination PaginationMeta `json:"pagination"`
}

// GetBatchExecutionsResponse Response model for listing batch executions.
type GetBatchExecutionsResponse struct {
	Data []BatchExecutionResponse `json:"data"`
	Pagination PaginationMeta `json:"pagination"`
}

// GetExecutionPoliciesResponse GetExecutionPoliciesResponse
type GetExecutionPoliciesResponse struct {
	Data []ExecutionPolicyResponse `json:"data"`
	Pagination PaginationMeta `json:"pagination"`
}

// HttpValidationError represents the HTTPValidationError type.
type HttpValidationError struct {
	Detail []ValidationError `json:"detail,omitempty"`
}

// IncludeOption represents the possible values for IncludeOption.
type IncludeOption string

const (
	IncludeOptionOutputs IncludeOption = "outputs"
)

// IngestCountsResponse File counts broken down by ingest method for the latest run.
type IngestCountsResponse struct {
	// Counts for the RAG ingest method
	Rag *IngestMethodCountsResponse `json:"rag,omitempty"`
	// Counts for the TAG (tables/columns) ingest method
	Tag *IngestMethodCountsResponse `json:"tag,omitempty"`
	// Counts for the reference-graph ingest method
	RefGraph *IngestMethodCountsResponse `json:"ref_graph,omitempty"`
}

// IngestMethodCountsResponse Per-method file counts produced by the latest ingest run.
type IngestMethodCountsResponse struct {
	// Total files processed by this ingest method
	Total int64 `json:"total"`
	// Files newly added in this run
	New *int64 `json:"new,omitempty"`
	// Files re-processed because they changed
	Updated *int64 `json:"updated,omitempty"`
}

// IngestMethodSummary Per-method aggregate counts for the current ingest run.
type IngestMethodSummary struct {
	// Ingest method name (e.g. 'rag', 'tag', 'ref_graph')
	Method string `json:"method"`
	// Total files this method intends to process
	TotalFiles *int64 `json:"total_files,omitempty"`
	// Files this method has finished processing
	ProcessedFiles *int64 `json:"processed_files,omitempty"`
	// Files added in this run
	Adds *int64 `json:"adds,omitempty"`
	// Files re-processed because they changed
	Updates *int64 `json:"updates,omitempty"`
	// Files that failed during processing. Failed files are counted against the method that indexes documents (`RAG`), since that is where the run reports them
	Errors *int64 `json:"errors,omitempty"`
	// Files that produced warnings during processing
	Warnings *int64 `json:"warnings,omitempty"`
}

// IngestRun One ingest run of one method, from the datasource's ingest history.
type IngestRun struct {
	// Identifier of the run. List its files at GET /datasources/{id}/ingest-runs/{run_id}/files
	RunId string `json:"run_id"`
	// Ingest method the run belongs to (e.g. `RAG`, `TAG`, `RefGraph`). One ingest of a datasource has a run for each method it uses
	Method string `json:"method"`
	// ISO 8601 timestamp of the first file the run recorded
	StartedAt *string `json:"started_at,omitempty"`
	// ISO 8601 timestamp of the last file the run recorded
	CompletedAt *string `json:"completed_at,omitempty"`
	// Files the run recorded
	Files *int64 `json:"files,omitempty"`
	// Files the run added
	Added *int64 `json:"added,omitempty"`
	// Files the run re-processed because they changed
	Updated *int64 `json:"updated,omitempty"`
}

// IngestRunFailure Why an ingest run stopped.
type IngestRunFailure struct {
	// The stage that failed, such as `discovery`, `documents` or `run`. An open set
	Stage string `json:"stage"`
	// A stable code for the failure, such as `stage_failed`
	Code string `json:"code"`
	// What went wrong, for a person to read
	Message string `json:"message"`
}

// IngestRunFile A file an ingest run recorded.
type IngestRunFile struct {
	// ID of the data element
	DataElementId string `json:"data_element_id"`
	// Name of the data element, when it still exists
	Name *string `json:"name,omitempty"`
	// Path of the data element, when it still exists
	Path *string `json:"path,omitempty"`
	// What the run did with the file: `added` or `updated`. An open set
	Operation string `json:"operation"`
	// Ingest method that recorded the file
	Method string `json:"method"`
	// ISO 8601 timestamp when the run recorded the file
	IngestedAt string `json:"ingested_at"`
}

// IngestRunFilesResponse The files one ingest run recorded.
type IngestRunFilesResponse struct {
	// ID of the datasource
	DatasourceId string `json:"datasource_id"`
	// Identifier of the run
	RunId string `json:"run_id"`
	// Files the run recorded, newest first. Empty for a run this datasource does not have
	Items []IngestRunFile `json:"items"`
}

// IngestRunListResponse A datasource's ingest runs, newest first.
type IngestRunListResponse struct {
	// Page of ingest runs
	Items []IngestRun `json:"items"`
	// Pass to the next request as `cursor` to fetch the next page. Null when there are no more pages
	NextCursor *string `json:"next_cursor,omitempty"`
	// True if more pages are available
	HasNext *bool `json:"has_next,omitempty"`
}

// IngestRunSummary File counts of a finished ingest run.
type IngestRunSummary struct {
	// Files the run processed
	Processed *int64 `json:"processed,omitempty"`
	// Files the run processed successfully
	Succeeded *int64 `json:"succeeded,omitempty"`
	// Files the run failed to process. List them with GET /datasources/{id}/data-elements?stage_status=failed
	Failed *int64 `json:"failed,omitempty"`
}

// IngestStatus represents the possible values for IngestStatus.
type IngestStatus string

const (
	IngestStatusNotStarted IngestStatus = "not_started"
	IngestStatusRunning IngestStatus = "running"
	IngestStatusCompleted IngestStatus = "completed"
	IngestStatusFailed IngestStatus = "failed"
	IngestStatusCanceled IngestStatus = "canceled"
	IngestStatusTerminated IngestStatus = "terminated"
	IngestStatusTimedOut IngestStatus = "timed_out"
	IngestStatusUnknown IngestStatus = "unknown"
)

// IngestStatusResponse Status of the most recent ingest run for a datasource.
type IngestStatusResponse struct {
	// ID of the datasource
	DatasourceId string `json:"datasource_id"`
	// Overall run status
	Status IngestStatus `json:"status"`
	// ISO 8601 timestamp when this run started
	StartedAt *string `json:"started_at,omitempty"`
	// ISO 8601 timestamp when this run finished — null while still running
	CompletedAt *string `json:"completed_at,omitempty"`
	// Per-method progress and counts for this run
	Methods []IngestMethodSummary `json:"methods,omitempty"`
	// How the run ended, once it has: `succeeded`, `completed_with_errors` (it finished but some files or steps failed) or `failed` (it stopped). Null while it runs
	Outcome *string `json:"outcome,omitempty"`
	// Why the run stopped, when `outcome` is `failed`
	Failure *IngestRunFailure `json:"failure,omitempty"`
	// Files the run processed, succeeded and failed, once it has finished
	Summary *IngestRunSummary `json:"summary,omitempty"`
	// True when more ingest work is waiting to run after this one, such as an upload that arrived while it ran
	Queued *bool `json:"queued,omitempty"`
}

// IntegrationConnector Connect using an existing integration's saved credentials. Integrations are created in the Meibel app.
type IntegrationConnector struct {
	// Id of the integration to use, from GET /integrations
	IntegrationId string `json:"integration_id"`
	// Saved config to use as the base — omit to use the integration's default config
	ConfigId *string `json:"config_id,omitempty"`
	// Partial override merged on top of the saved config
	Config map[string]interface{} `json:"config,omitempty"`
}

// IntegrationConnectorSummary Public-facing summary of an integration-backed connector. Credentials are never included.
type IntegrationConnectorSummary struct {
	// Display name of the connector type this integration uses
	ConnectorName string `json:"connector_name"`
	// Non-credential config in effect for this datasource
	Config map[string]interface{} `json:"config,omitempty"`
}

// IntegrationListResponse Every integration belonging to the calling customer.
type IntegrationListResponse struct {
	Integrations []IntegrationResponse `json:"integrations"`
}

// IntegrationResponse An integration. Never includes credentials.
type IntegrationResponse struct {
	// Integration id — pass as `integration_id` when creating a datasource
	Id string `json:"id"`
	// Connector type id
	TypeId string `json:"type_id"`
	// Label for this integration
	Name string `json:"name"`
	// What this integration is used for
	Description *string `json:"description,omitempty"`
	// Display name of the connector this integration uses. Null if its connector type is unavailable
	ConnectorName *string `json:"connector_name,omitempty"`
	// Category of the connector (Database, API, File Storage, Web, Destination, MCP). Null if its connector type is unavailable
	Group *string `json:"group,omitempty"`
	// Whether a datasource can be created on this integration. False for MCP and destination connectors
	CanBackDatasource bool `json:"can_back_datasource"`
	// Connection state, e.g. active, needs_reconnect, pending_authorization. Reconnect in the Meibel app before creating a datasource on one that needs it
	SyncStatus *string `json:"sync_status,omitempty"`
	// Id of the integration's default config, created with the integration. Used when a datasource is created without a `config_id`
	ConfigId *string `json:"config_id,omitempty"`
	// This integration's configs, limited to those visible to the request's project. Pick one for `config_id` when creating a datasource
	Configs []ConfigResponse `json:"configs,omitempty"`
	CreatedAt *time.Time `json:"created_at,omitempty"`
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
}

// IssueCategory represents the possible values for IssueCategory.
type IssueCategory string

const (
	IssueCategoryInput IssueCategory = "input"
	IssueCategoryExtraction IssueCategory = "extraction"
	IssueCategoryOutput IssueCategory = "output"
	IssueCategoryOutputQuality IssueCategory = "output_quality"
	IssueCategorySchemaMismatch IssueCategory = "schema_mismatch"
	IssueCategoryGrounding IssueCategory = "grounding"
	IssueCategoryConfiguration IssueCategory = "configuration"
	IssueCategoryInfrastructure IssueCategory = "infrastructure"
	IssueCategoryProcessing IssueCategory = "processing"
)

// IssueCount IssueCount
type IssueCount struct {
	// Issues of this kind, summed over their count.
	Occurrences int64 `json:"occurrences"`
	// Items (succeeded or failed) with at least one issue of this kind.
	Items int64 `json:"items"`
}

// IssueCounts Execution totals over every item, succeeded and failed.
type IssueCounts struct {
	// Per severity ('info', 'warning', 'error').
	BySeverity map[string]IssueCount `json:"by_severity,omitempty"`
	// Per category.
	ByCategory map[string]IssueCount `json:"by_category,omitempty"`
	// Per issue code.
	ByCode map[string]IssueCount `json:"by_code,omitempty"`
}

// IssueScope Where the issue happened. Every field is optional.
type IssueScope struct {
	// The input file (or output file) the issue is about.
	File *string `json:"file,omitempty"`
	// The workbook sheet the issue is about.
	Sheet *string `json:"sheet,omitempty"`
	// 1-based row numbers in the source (sheet or file) the issue is about.
	Rows []int64 `json:"rows,omitempty"`
	// The output artifact the issue is about.
	Artifact *string `json:"artifact,omitempty"`
}

// IssueSeverity represents the possible values for IssueSeverity.
type IssueSeverity string

const (
	IssueSeverityInfo IssueSeverity = "info"
	IssueSeverityWarning IssueSeverity = "warning"
	IssueSeverityError IssueSeverity = "error"
)

// LegacyBatchExecutionParams LegacyBatchExecutionParams
type LegacyBatchExecutionParams struct {
	Concurrency *int64 `json:"concurrency,omitempty"`
	RetryLimit *int64 `json:"retry_limit,omitempty"`
	ItemTimeoutSeconds *int64 `json:"item_timeout_seconds,omitempty"`
}

// LegacyBatchInputConfig LegacyBatchInputConfig
type LegacyBatchInputConfig struct {
	DatasourceId string `json:"datasource_id"`
	Filters *LegacyBatchInputFilters `json:"filters,omitempty"`
}

// LegacyBatchInputFilters LegacyBatchInputFilters
type LegacyBatchInputFilters struct {
	Regex *string `json:"regex,omitempty"`
	MediaTypes []string `json:"media_types,omitempty"`
	ElementIds []string `json:"element_ids,omitempty"`
	// Glob patterns of input files to skip, e.g. `["*.tmp", "__MACOSX/"]`. Absent, null or `[]` = skip nothing; a list is used exactly as given. A pattern without `/` matches a file name (the last path segment) in any folder; a pattern ending in `/` (no other `/`) matches a folder name anywhere in the path, so everything under it is skipped. `*` matches any characters within one name, `?` exactly one; matching ignores case. Any other `/` (leading or in the middle) and `**` are rejected, as are empty patterns, control characters, patterns over 200 characters and more than 100 patterns. On update, a `filters` object without `exclude` (or with null) keeps the current list.
	Exclude []string `json:"exclude,omitempty"`
	AdditionalProperties map[string]interface{} `json:"additional_properties,omitempty"`
}

// LegacyBatchOutputConfig LegacyBatchOutputConfig
type LegacyBatchOutputConfig struct {
	DatasourceId *string `json:"datasource_id,omitempty"`
}

// LegacyBatchSpecJson LegacyBatchSpecJson
type LegacyBatchSpecJson struct {
	Name string `json:"name"`
	Version *string `json:"version,omitempty"`
	// AgentDefinition ID
	Agent string `json:"agent"`
	UserMessage *string `json:"user_message,omitempty"`
	Input LegacyBatchInputConfig `json:"input"`
	Output *LegacyBatchOutputConfig `json:"output,omitempty"`
	Execution *LegacyBatchExecutionParams `json:"execution,omitempty"`
	AdditionalProperties map[string]interface{} `json:"additional_properties,omitempty"`
}

// McpServerConfig Server-wide access controls for one MCP tool entry on an agent.  A ``type: mcp`` tool entry gives the agent every tool the MCP server exposes, including tools the server adds later. A constraint repeated per tool cannot cover a tool added later. ``global`` applies to whatever the server exposes, including tools nobody has seen yet.  Keyed by the spec entry name in ``ExecutionPolicy.mcp_servers``, which is also the prefix on each instance's tool name.  ``tools`` holds per-tool entries keyed by the server's own tool name, unprefixed (``atlassian-search``, not ``atlassian__atlassian-search``), since the section already scopes them to this server. There is no top-level ``tools`` section on the policy: every tool is addressed under whatever provides it, so there is one place to look.  ``global`` composes with a per-tool entry the same way two policies do: ``$and`` on a shared parameter, union across parameters, ``disabled`` sticky. It can only narrow, never relax.  Constraints must be flat: a parameter name mapped to an operator spec. Document-level ``$and``/``$or``/``$not`` span parameters and cannot be expanded per tool without changing meaning on tools that lack one of them, so they are rejected.
type McpServerConfig struct {
	// Constraints applied to every tool this server exposes, as if written on each one individually.
	Global *ToolConfig `json:"global,omitempty"`
	// Per-tool access controls, keyed by the tool's own name as the server reports it (unprefixed). Composed with 'global' via $and on a shared parameter.
	Tools map[string]ToolConfig `json:"tools,omitempty"`
}

// MeOrganization represents the MeOrganization type.
type MeOrganization struct {
	// The organization's id.
	Id string `json:"id"`
	// The organization's name. Null when it can't be read.
	Name *string `json:"name,omitempty"`
}

// MeProject represents the MeProject type.
type MeProject struct {
	// The project's id.
	Id string `json:"id"`
	// The project's name. Null when it can't be read.
	Name *string `json:"name,omitempty"`
}

// MeResponse Who the request is made as: the API key's organization and project.
type MeResponse struct {
	// The organization the API key belongs to.
	Organization MeOrganization `json:"organization"`
	// The project the API key belongs to, which every request works in. Null for a key with no project.
	Project *MeProject `json:"project,omitempty"`
}

// MeibelDocumentResult Full structured parse result (meibel format).
type MeibelDocumentResult struct {
	Elements []DocumentElement `json:"elements"`
	Pages int64 `json:"pages"`
	Tables int64 `json:"tables"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// MessageEntry MessageEntry
type MessageEntry struct {
	Role string `json:"role"`
	Message string `json:"message"`
	SignalId string `json:"signal_id"`
	Timestamp time.Time `json:"timestamp"`
}

// MetadataConfigRequest Configure automatic metadata extraction from documents on ingest.
type MetadataConfigRequest struct {
	// Use 'catalog' to select a pre-built extraction model (set model_id); use 'custom' to define your own fields (set fields)
	Type string `json:"type"`
	// Pre-built model ID from the metadata model catalog — required when type is 'catalog'
	ModelId *string `json:"model_id,omitempty"`
	// Custom field definitions to extract — required when type is 'custom'
	Fields []MetadataField `json:"fields,omitempty"`
}

// MetadataConfigRequestType represents the possible values for type.
type MetadataConfigRequestType string

const (
	MetadataConfigRequestTypeCatalog MetadataConfigRequestType = "catalog"
	MetadataConfigRequestTypeCustom MetadataConfigRequestType = "custom"
)

// MetadataConfigResponse Current metadata extraction configuration on a datasource.
type MetadataConfigResponse struct {
	// 'catalog' = using a pre-built model, 'custom' = user-defined fields, 'default' = no extraction configured
	Type string `json:"type"`
	// Catalog model ID — only set when type is 'catalog'
	ModelId *string `json:"model_id,omitempty"`
	// Resolved field definitions in effect. Empty when type is 'default'
	Fields []MetadataField `json:"fields"`
}

// MetadataConfigResponseType represents the possible values for type.
type MetadataConfigResponseType string

const (
	MetadataConfigResponseTypeCatalog MetadataConfigResponseType = "catalog"
	MetadataConfigResponseTypeCustom MetadataConfigResponseType = "custom"
	MetadataConfigResponseTypeDefault MetadataConfigResponseType = "default"
)

// MetadataField A single field extracted from documents during ingest.
type MetadataField struct {
	// Field name (snake_case)
	Name string `json:"name"`
	// Data type of the field
	Type string `json:"type"`
	// What this field captures
	Description string `json:"description"`
	// Whether this field is indexed for filtering
	Index *bool `json:"index,omitempty"`
}

// MetadataFieldType represents the possible values for type.
type MetadataFieldType string

const (
	MetadataFieldTypeString MetadataFieldType = "string"
	MetadataFieldTypeInteger MetadataFieldType = "integer"
	MetadataFieldTypeFloat MetadataFieldType = "float"
	MetadataFieldTypeBoolean MetadataFieldType = "boolean"
	MetadataFieldTypeDatetime MetadataFieldType = "datetime"
	MetadataFieldTypeUuid MetadataFieldType = "uuid"
	MetadataFieldTypeGeo MetadataFieldType = "geo"
	MetadataFieldTypeListString MetadataFieldType = "list[string]"
)

// MoveDocumentsRequest Move documents into a datasource.
//
// 
// The documents are referenced by the job IDs returned when they were parsed
// (e.g. the job_id from `parseDocument` / `client.documents.parse(...)`),
// not by object-storage paths.
// 
// Either target an existing datasource with datasource_id, or create a new
// one by supplying new_datasource_name. Customer and project context are
// injected from request headers, not the body.
type MoveDocumentsRequest struct {
	// Job IDs of the documents to move (e.g. the job_id returned by parseDocument)
	Documents []string `json:"documents"`
	// Existing datasource to move documents into. Mutually exclusive with new_datasource_name.
	DatasourceId *string `json:"datasource_id,omitempty"`
	// Name for a new datasource created to hold the documents. Mutually exclusive with datasource_id.
	NewDatasourceName *string `json:"new_datasource_name,omitempty"`
	// Optional metadata extraction config applied to a newly created datasource. Ignored when datasource_id is set.
	MetadataConfig *MetadataConfigRequest `json:"metadata_config,omitempty"`
}

// MoveDocumentsResponse Result of starting an asynchronous document move workflow.
type MoveDocumentsResponse struct {
	// ID of the datasource the documents are being moved into
	DatasourceId string `json:"datasource_id"`
	// ID of the move workflow - poll for completion
	WorkflowId string `json:"workflow_id"`
	// Number of documents submitted for move
	DocumentsCount int64 `json:"documents_count"`
}

// OutputRef Which output. Today always a turn's answer (`kind: "answer"`, `name: "answer"`).
type OutputRef struct {
	SessionId string `json:"session_id"`
	Turn int64 `json:"turn"`
	// `answer`. Outputs per tool result and per artifact come later.
	Kind string `json:"kind"`
	Name string `json:"name"`
}

// PaginationMeta Pagination metadata included in list responses.
type PaginationMeta struct {
	// Total number of items matching the query
	Total int64 `json:"total"`
	// Number of items skipped
	Offset int64 `json:"offset"`
	// Maximum number of items returned (None means no limit applied)
	Limit *int64 `json:"limit,omitempty"`
}

// ParseDocumentResponse Returned from POST /documents (async).
type ParseDocumentResponse struct {
	JobId string `json:"job_id"`
	// Job status, e.g. 'queued'
	Status string `json:"status"`
}

// ProcessDocumentResponse Returned from POST /documents/process (sync).
type ProcessDocumentResponse struct {
	JobId string `json:"job_id"`
	// 'completed'
	Status string `json:"status"`
	// MeibelDocumentResult for meibel format, str for markdown
	Result interface{} `json:"result"`
}

// PublishAgentDefinitionRequest Request model for publishing the current draft of an agent.
type PublishAgentDefinitionRequest struct {
	// User-provided description of what changed in this version
	CommitMessage string `json:"commit_message"`
}

// PublishAgentDefinitionResponse Response model for a publish event.
type PublishAgentDefinitionResponse struct {
	// Registry entry ID
	Id string `json:"id"`
	// Catalog URN of the published AgentDefinition version
	AgentDefinitionUrn string `json:"agent_definition_urn"`
	// Agent name
	AgentName string `json:"agent_name"`
	// Published version slug
	Version string `json:"version"`
	// Display name of the published version
	DisplayName string `json:"display_name"`
	// User-provided description of what changed in this version
	CommitMessage string `json:"commit_message"`
	// Timestamp of the publish event
	PublishedAt time.Time `json:"published_at"`
	// User who published
	PublishedBy *string `json:"published_by,omitempty"`
}

// RagConstraints Constraints for RAG (vector search) queries within a datasource.  Controls which documents the agent can retrieve via vector search.  Filters use constraint dicts with $-prefixed operators. Plain values are automatically normalized to ``{"$eq": value}`` on construction.  Built-in fields:   - ``data_element.__id__``: scope by data element ID   - ``data_element.__name__``: scope by original filename  Custom indexed metadata fields (e.g., ``author``, ``document_type``) are also supported when configured on the datasource.  Supported operators:   - Comparison: ``$eq``, ``$ne``, ``$gt``, ``$gte``, ``$lt``, ``$lte``   - Set: ``$in``, ``$nin``   - Logical: ``$and``, ``$or``, ``$not``
type RagConstraints struct {
	// max_iterations_per_user_message and/or message_wait_timeout_seconds
	Filter map[string]interface{} `json:"filter,omitempty"`
}

// RestoreAgentVersionRequest represents the RestoreAgentVersionRequest type.
type RestoreAgentVersionRequest struct {
	// Why, recorded in the version history.
	Note *string `json:"note,omitempty"`
}

// RunItemBuckets Where a finished run's files landed, each file in exactly one bucket (skipped files are left out). Unified runs only.
type RunItemBuckets struct {
	// Succeeded with no error or warning issue (info notes don't count)
	Clean int64 `json:"clean"`
	// Succeeded with at least one warning issue and no error issue
	WarningsOnly int64 `json:"warnings_only"`
	// Succeeded with at least one error issue (any attempt), which a setting tolerated
	FinishedWithErrors int64 `json:"finished_with_errors"`
	// Failed
	Failed int64 `json:"failed"`
}

// RunOutput represents the RunOutput type.
type RunOutput struct {
	Ref OutputRef `json:"ref"`
	// The answer; citations are marked `[n]`
	Text string `json:"text"`
	// In number order
	Citations []Citation `json:"citations,omitempty"`
	SignalId string `json:"signal_id"`
	Turn int64 `json:"turn"`
	Scores RunOutputScores `json:"scores"`
}

// RunOutputScores Scores are never final when `run` returns: `pending` or `not_configured`. Read them later with
//
// `GET /sessions/{session_id}/outputs?signal_id=...`.
type RunOutputScores struct {
	State string `json:"state"`
	Covers *string `json:"covers,omitempty"`
}

// RunResponseWithOutputs The `run` reply. `outputs` is present only when the request asked for `include=outputs`.
type RunResponseWithOutputs struct {
	// Unique ID for this message exchange
	SignalId string `json:"signal_id"`
	// The structured response
	Response ChatResponse `json:"response"`
	// The assistant response in text-format
	AssistantResponse string `json:"assistant_response"`
	// Tool calls made during response generation
	ToolActivity []ToolActivity `json:"tool_activity,omitempty"`
	// LLM thinking/reasoning content
	Thinking *string `json:"thinking,omitempty"`
	// Token usage statistics
	TokenUsage map[string]int64 `json:"token_usage,omitempty"`
	// With `include=outputs` only
	Outputs []RunOutput `json:"outputs,omitempty"`
}

// ScoreSummary Aggregated summary of scoring jobs matching identity context filters.
type ScoreSummary struct {
	// Overall status across the matched scoring jobs. Null if no jobs matched the filters.
	Status *string `json:"status,omitempty"`
	// Average score across all completed jobs matching the filters.
	AggregateScore interface{} `json:"aggregate_score,omitempty"`
	// Average score per scoring module, keyed by module name.
	ModuleScores map[string]interface{} `json:"module_scores,omitempty"`
	// Number of completed scoring jobs per module.
	NJobsPerModule map[string]int64 `json:"n_jobs_per_module,omitempty"`
	// Job IDs matching the filters.
	JobIds []string `json:"job_ids,omitempty"`
	// Per-turn score breakdowns, ordered by turn number ascending with null-turn last.
	Turns []TurnSummary `json:"turns,omitempty"`
}

// AggregateScoreFloat64 returns AggregateScore as a float64; ok is false when it is unset.
func (m ScoreSummary) AggregateScoreFloat64() (value float64, ok bool) {
	return NumberAsFloat64(m.AggregateScore)
}

// ScoreValue represents the ScoreValue type.
type ScoreValue struct {
	Value float64 `json:"value"`
	// `likert` (0-10) or `unit_float` (0-1)
	ScoreType string `json:"score_type"`
}

// ScoringJobResponse A confidence scoring job record with metadata and scores only.
type ScoringJobResponse struct {
	// Unique identifier for this scoring job.
	JobId string `json:"job_id"`
	// The agent, workflow, and tool context that produced the scored output.
	AgentIdentityContext AgentIdentityContext `json:"agent_identity_context"`
	// The scoring module used to evaluate the output. Judge-based modules (e.g. correctness, coherence, faithfulness) produce scores on a 0–10 scale. Statistical modules (e.g. observed_consistency, data_grounding) produce scores on a 0.0–1.0 scale.
	Module string `json:"module"`
	// Current status of the scoring job: submitted, in_progress, completed, failed, or not_run.
	Status string `json:"status"`
	// The computed confidence score, or null if the job has not completed. Range depends on the module: 0–10 (integer) for judge-based modules, 0.0–1.0 for statistical modules.
	Score interface{} `json:"score,omitempty"`
	// Human-readable explanation of the score.
	Explanation *string `json:"explanation,omitempty"`
}

// ScoreFloat64 returns Score as a float64; ok is false when it is unset.
func (m ScoringJobResponse) ScoreFloat64() (value float64, ok bool) {
	return NumberAsFloat64(m.Score)
}

// SessionListResponse represents the SessionListResponse type.
type SessionListResponse struct {
	Data []SessionSummary `json:"data"`
	Total int64 `json:"total"`
	Offset int64 `json:"offset"`
	Limit *int64 `json:"limit,omitempty"`
}

// SessionMessageItem represents the SessionMessageItem type.
type SessionMessageItem struct {
	Type string `json:"type"`
	Timestamp *string `json:"timestamp,omitempty"`
	Message *string `json:"message,omitempty"`
	SignalId *string `json:"signal_id,omitempty"`
	ToolId *string `json:"tool_id,omitempty"`
	ToolName *string `json:"tool_name,omitempty"`
	Arguments map[string]interface{} `json:"arguments,omitempty"`
	Result *string `json:"result,omitempty"`
}

// SessionMessagesResponse represents the SessionMessagesResponse type.
type SessionMessagesResponse struct {
	AgentId *string `json:"agent_id,omitempty"`
	AgentName *string `json:"agent_name,omitempty"`
	Version *string `json:"version,omitempty"`
	Messages []SessionMessageItem `json:"messages"`
}

// SessionOutput represents the SessionOutput type.
type SessionOutput struct {
	Ref OutputRef `json:"ref"`
	// The answer; citations are marked `[n]`
	Text string `json:"text"`
	// In number order
	Citations []Citation `json:"citations,omitempty"`
}

// SessionOutputsResponse represents the SessionOutputsResponse type.
type SessionOutputsResponse struct {
	SessionId string `json:"session_id"`
	// Oldest first
	Turns []SessionTurn `json:"turns"`
	// Pass as `cursor` for the next page; null on the last page
	NextCursor *string `json:"next_cursor,omitempty"`
}

// SessionSummary represents the SessionSummary type.
type SessionSummary struct {
	SessionId string `json:"session_id"`
	Status string `json:"status"`
	StartTime time.Time `json:"start_time"`
	EndTime *time.Time `json:"end_time,omitempty"`
	AgentName *string `json:"agent_name,omitempty"`
	AgentVersion *string `json:"agent_version,omitempty"`
	MessagesCount *int64 `json:"messages_count,omitempty"`
	TokenUsage map[string]interface{} `json:"token_usage,omitempty"`
	Result []map[string]interface{} `json:"result,omitempty"`
	// The agent's permanent id (use it with the `/agents/{agent_id}` routes). Null for a session of an agent saved before permanent ids.
	AgentId *string `json:"agent_id,omitempty"`
	// The deployment the session ran on; null when it ran on none.
	DeploymentId *string `json:"deployment_id,omitempty"`
	// The Meibel user id of whoever started the session; null when not recorded.
	Owner *string `json:"owner,omitempty"`
}

// SessionTurn represents the SessionTurn type.
type SessionTurn struct {
	// The message's position in the session, from 1
	Turn int64 `json:"turn"`
	// The id `run` and `run/stream` return for the message
	SignalId *string `json:"signal_id,omitempty"`
	// `running`, `completed`, `failed`, `input_required` or `unknown`
	Status string `json:"status"`
	Question string `json:"question"`
	AskedAt *string `json:"asked_at,omitempty"`
	AnsweredAt *string `json:"answered_at,omitempty"`
	// Why the turn failed (`failed` only)
	Error *string `json:"error,omitempty"`
	Outputs []SessionOutput `json:"outputs,omitempty"`
	Scores TurnScores `json:"scores"`
}

// Source A source or citation in the response. Every field except ``title`` is optional, so citations from older sessions that lack the newer provenance fields (``datasource_id``, ``original_filename``, ``page_number``, ``section_headings``, ``tool_name``, ``chunk_id``, ``item_labels``, ``regions``, ``tables``) still validate.
type Source struct {
	Title string `json:"title"`
	Url *string `json:"url,omitempty"`
	Snippet *string `json:"snippet,omitempty"`
	DataElementId *string `json:"data_element_id,omitempty"`
	DatasourceId *string `json:"datasource_id,omitempty"`
	OriginalFilename *string `json:"original_filename,omitempty"`
	PageNumber *int64 `json:"page_number,omitempty"`
	SectionHeadings []string `json:"section_headings,omitempty"`
	RelevanceScore interface{} `json:"relevance_score,omitempty"`
	ToolName *string `json:"tool_name,omitempty"`
	ChunkId *string `json:"chunk_id,omitempty"`
	ItemLabels []string `json:"item_labels,omitempty"`
	Regions []SourceRegion `json:"regions,omitempty"`
	Tables []string `json:"tables,omitempty"`
}

// RelevanceScoreFloat64 returns RelevanceScore as a float64; ok is false when it is unset.
func (m Source) RelevanceScoreFloat64() (value float64, ok bool) {
	return NumberAsFloat64(m.RelevanceScore)
}

// SourceRegion One box of a cited chunk on a page, in Docling coordinates (PDF points).  Page coordinates only; never carries document text.
type SourceRegion struct {
	Page int64 `json:"page"`
	L interface{} `json:"l"`
	T interface{} `json:"t"`
	R interface{} `json:"r"`
	B interface{} `json:"b"`
	CoordOrigin *string `json:"coord_origin,omitempty"`
}

// LFloat64 returns L as a float64; ok is false when it is unset.
func (m SourceRegion) LFloat64() (value float64, ok bool) {
	return NumberAsFloat64(m.L)
}

// TFloat64 returns T as a float64; ok is false when it is unset.
func (m SourceRegion) TFloat64() (value float64, ok bool) {
	return NumberAsFloat64(m.T)
}

// RFloat64 returns R as a float64; ok is false when it is unset.
func (m SourceRegion) RFloat64() (value float64, ok bool) {
	return NumberAsFloat64(m.R)
}

// BFloat64 returns B as a float64; ok is false when it is unset.
func (m SourceRegion) BFloat64() (value float64, ok bool) {
	return NumberAsFloat64(m.B)
}

// SubmitDeepTransformFromDocument Reuse an already-parsed document instead of re-parsing an upload.
type SubmitDeepTransformFromDocument struct {
	// A document job id returned by POST /documents. Reuses that parse so the document is not parsed again. The document must belong to the calling customer.
	DocumentJobId string `json:"document_job_id"`
	// JSON Schema of the entities to extract
	Schema map[string]interface{} `json:"schema"`
	// Name of the root entity in the schema. Optional: when omitted it is resolved from the schema's `title` or inferred during extraction.
	RootName *string `json:"root_name,omitempty"`
	// Optional domain guidance for the extraction
	Guidance *string `json:"guidance,omitempty"`
	// Optional cap on the number of pages to process
	MaxPages *int64 `json:"max_pages,omitempty"`
}

// SubmitDeepTransformResponse represents the SubmitDeepTransformResponse type.
type SubmitDeepTransformResponse struct {
	// Poll status via GET /documents/deep-transform/{job_id}
	JobId string `json:"job_id"`
}

// SubmitDocumentTransformResponse represents the SubmitDocumentTransformResponse type.
type SubmitDocumentTransformResponse struct {
	// Poll via client.sessions.get(execution_id)
	ExecutionId string `json:"execution_id"`
}

// Table represents the Table type.
type Table struct {
	Cells []TableCell `json:"cells"`
	Rows int64 `json:"rows"`
	Cols int64 `json:"cols"`
	Bbox *BoundingBox `json:"bbox,omitempty"`
}

// TableCell represents the TableCell type.
type TableCell struct {
	Text string `json:"text"`
	Row int64 `json:"row"`
	Col int64 `json:"col"`
	RowSpan *int64 `json:"row_span,omitempty"`
	ColSpan *int64 `json:"col_span,omitempty"`
	Bbox *BoundingBox `json:"bbox,omitempty"`
}

// TableDescriptionUpdate A nested table-update entry used inside UpdateDatasourceRequest.tables.
type TableDescriptionUpdate struct {
	// Name of the table to update
	TableName string `json:"table_name"`
	// Updated description for the table (omit to leave unchanged)
	Description *string `json:"description,omitempty"`
	// Optional list of column-description updates for this table
	Columns []TagColumnUpdateItem `json:"columns,omitempty"`
}

// TableSummaryResponse Summary of a single table discovered on a structured datasource.
type TableSummaryResponse struct {
	// Table name
	Name string `json:"name"`
	// Human-authored description of the table
	Description *string `json:"description,omitempty"`
	// Number of columns on the table
	ColumnCount int64 `json:"column_count"`
}

// TagColumn A column on a structured-datasource table, with its description.
type TagColumn struct {
	// Column name as defined in the source table
	ColumnName string `json:"column_name"`
	// SQL data type of the column (e.g. 'varchar', 'integer')
	Type *string `json:"type,omitempty"`
	// Human-authored description of what this column represents
	Description *string `json:"description,omitempty"`
}

// TagColumnUpdateItem A single column-description update entry within an UpdateTagColumnsRequest.
type TagColumnUpdateItem struct {
	// Name of the column to update
	ColumnName string `json:"column_name"`
	// New description for the column
	Description string `json:"description"`
}

// TagConstraints Constraints for TAG (SQL/database) queries within a datasource.  Controls which tables and rows the agent can access, and which columns are redacted from query output.  Filters use constraint dicts with $-prefixed operators. Plain values are automatically normalized to ``{"$eq": value}`` on construction.  Supported operators:   - Comparison: ``$eq``, ``$ne``, ``$gt``, ``$gte``, ``$lt``, ``$lte``   - Set: ``$in``, ``$nin``   - Logical: ``$and``, ``$or``, ``$not``
type TagConstraints struct {
	// max_iterations_per_user_message and/or message_wait_timeout_seconds
	Filter map[string]interface{} `json:"filter,omitempty"`
	// Per-table column names to redact from query output. Keyed by table name; values are lists of column names. Columns remain usable in WHERE/JOIN — only the final result values are stripped.
	HiddenColumns map[string][]string `json:"hidden_columns,omitempty"`
	// Table names whose columns are fully redacted from query output. Tables remain queryable in WHERE/JOIN — only SELECT output is stripped.
	HiddenTables []string `json:"hidden_tables,omitempty"`
}

// TagTable A table on a structured datasource, with its description and optionally its columns.
type TagTable struct {
	// Table name as defined on the datasource
	TableName string `json:"table_name"`
	// Human-authored description of what this table represents
	Description *string `json:"description,omitempty"`
	// Columns on the table — only populated when explicitly requested via include_columns
	Columns []TagColumn `json:"columns,omitempty"`
}

// TagTableUpdateItem A single table-description update entry within an UpdateTagTablesRequest.
type TagTableUpdateItem struct {
	// Name of the table to update
	TableName string `json:"table_name"`
	// New description for the table
	Description string `json:"description"`
}

// ToolActivity Record of a tool call and its result.
type ToolActivity struct {
	ToolId string `json:"tool_id"`
	ToolName string `json:"tool_name"`
	Arguments map[string]interface{} `json:"arguments"`
	// max_iterations_per_user_message and/or message_wait_timeout_seconds
	Result map[string]interface{} `json:"result,omitempty"`
	Timestamp string `json:"timestamp"`
}

// ToolActivityEntry ToolActivityEntry
type ToolActivityEntry struct {
	ToolId string `json:"tool_id"`
	ToolCall ToolCallInfo `json:"tool_call"`
	ToolResult ToolResultInfo `json:"tool_result"`
}

// ToolCallInfo ToolCallInfo
type ToolCallInfo struct {
	ToolName string `json:"tool_name"`
	// max_iterations_per_user_message and/or message_wait_timeout_seconds
	Arguments map[string]interface{} `json:"arguments"`
	Sequence string `json:"sequence"`
	Timestamp string `json:"timestamp"`
}

// ToolConfig Access controls for a single tool instance.  Tools can be entirely disabled, gated behind human approval, or have their parameters constrained to specific values or ranges. Authored as ``McpServerConfig.global`` (applied to every tool the server exposes) or under ``McpServerConfig.tools`` keyed by the server's own tool name. After resolution the same shape sits in ``ExecutionPolicy.resolved_tools`` keyed by tool instance name, which is what enforcement reads.  Variable constraints use the same $-prefixed operators as datasource filters. Plain values are automatically normalized to ``{"$eq": value}`` on construction. All constraints are:   1. Annotated in the tool's parameter schema (visible to the LLM)   2. Validated at execution time (enforced by the platform)  Supported operators:   - Comparison: ``$eq``, ``$ne``, ``$gt``, ``$gte``, ``$lt``, ``$lte``   - Set: ``$in``, ``$nin``   - String: ``$contains``, ``$not_contains``, ``$starts_with``,     ``$ends_with``, ``$matches_regex``, ``$min_length``, ``$max_length``   - Presence: ``$exists``   - Logical: ``$and``, ``$or``, ``$not``
type ToolConfig struct {
	// When true, the tool is removed from the agent's toolkit for this session. The agent will not be able to invoke it.
	Disabled *bool `json:"disabled,omitempty"`
	// When true, the tool cannot execute until a human approves the call. Sticky, like 'disabled': a policy can demand approval for a tool the agent spec did not gate, but can never waive approval the spec or another policy already requires. Leaving it unset keeps whatever the tool instance already specifies.
	RequireApproval *bool `json:"require_approval,omitempty"`
	// max_iterations_per_user_message and/or message_wait_timeout_seconds
	Variables map[string]interface{} `json:"variables,omitempty"`
}

// ToolResultInfo ToolResultInfo
type ToolResultInfo struct {
	ToolName string `json:"tool_name"`
	Result *string `json:"result,omitempty"`
	Sequence string `json:"sequence"`
	Timestamp string `json:"timestamp"`
}

// TransformDocumentResponse represents the TransformDocumentResponse type.
type TransformDocumentResponse struct {
	// Execution ID for debugging/tracing
	ExecutionId string `json:"execution_id"`
	// Extracted artifact data
	Data map[string]interface{} `json:"data"`
	// LLM token consumption
	TokenUsage map[string]interface{} `json:"token_usage,omitempty"`
}

// TriggerIngestResponse Acknowledgement that ingest was kicked off for a datasource.
type TriggerIngestResponse struct {
	// Human-readable confirmation message
	Message string `json:"message"`
	// ID of the datasource ingest was triggered on
	DatasourceId string `json:"datasource_id"`
}

// TurnScoreJob represents the TurnScoreJob type.
type TurnScoreJob struct {
	JobId *string `json:"job_id,omitempty"`
	Module *string `json:"module,omitempty"`
	// `submitted`, `in_progress`, `completed`, `failed` or `not_run`
	Status *string `json:"status,omitempty"`
	Score *ScoreValue `json:"score,omitempty"`
	Explanation *string `json:"explanation,omitempty"`
}

// TurnScores The turn's confidence-scoring jobs. They score every model step of the turn, not only the answer.
type TurnScores struct {
	// `not_configured` (the agent has no confidence scoring), `pending` (scores are still coming), `complete` (every job has ended; each keeps its own status) or `unavailable` (the scoring service did not answer; retry).
	State string `json:"state"`
	// What the jobs score: `turn`
	Covers *string `json:"covers,omitempty"`
	Jobs []TurnScoreJob `json:"jobs,omitempty"`
}

// TurnSummary Per-turn score aggregation.
type TurnSummary struct {
	// Agent turn number, or null for jobs without a turn assignment.
	Turn *int64 `json:"turn,omitempty"`
	// Overall status for this turn's jobs.
	Status *string `json:"status,omitempty"`
	// Average score across this turn's completed jobs.
	AggregateScore interface{} `json:"aggregate_score,omitempty"`
	// Average score per module for this turn.
	ModuleScores map[string]interface{} `json:"module_scores,omitempty"`
	// Job count per module for this turn.
	NJobsPerModule map[string]int64 `json:"n_jobs_per_module,omitempty"`
	// Job IDs for this turn.
	JobIds []string `json:"job_ids,omitempty"`
}

// AggregateScoreFloat64 returns AggregateScore as a float64; ok is false when it is unset.
func (m TurnSummary) AggregateScoreFloat64() (value float64, ok bool) {
	return NumberAsFloat64(m.AggregateScore)
}

// UpdateAgentArtifactRequest Request model for updating an agent artifact. Name is intentionally excluded as it serves as the stable identifier for a version chain and cannot be changed.
type UpdateAgentArtifactRequest struct {
	// Human-readable name of the artifact
	DisplayName *string `json:"display_name,omitempty"`
	// Artifact type
	Type *ArtifactType `json:"type,omitempty"`
	// Description of the artifact
	Description *string `json:"description,omitempty"`
	// Whether agent must produce this artifact
	Required *bool `json:"required,omitempty"`
	// max_iterations_per_user_message and/or message_wait_timeout_seconds
	SchemaDef map[string]interface{} `json:"schema_def,omitempty"`
	// Maximum artifact size in bytes
	MaxSizeBytes *int64 `json:"max_size_bytes,omitempty"`
	// Storage strategy
	StorageStrategy *ArtifactStorageStrategy `json:"storage_strategy,omitempty"`
}

// UpdateAgentDefinitionRequest Request model for updating an agent definition. Name is intentionally excluded as it serves as the stable identifier for a version chain and cannot be changed.
type UpdateAgentDefinitionRequest struct {
	// Human-readable name of the agent
	DisplayName *string `json:"display_name,omitempty"`
	// System prompt/instructions
	Instructions *string `json:"instructions,omitempty"`
	// Agent type
	Type *string `json:"type,omitempty"`
	// Description of the agent
	Description *string `json:"description,omitempty"`
	// LLM model to use
	LlmModel *string `json:"llm_model,omitempty"`
	// LLM provider name (e.g. Anthropic, OpenAI)
	LlmModelProvider *string `json:"llm_model_provider,omitempty"`
	// List of fallback models
	FallbackModels []string `json:"fallback_models,omitempty"`
	// Datasource IDs the agent has access to
	Datasources []string `json:"datasources,omitempty"`
	// Tools configuration
	Tools []AgentToolDefinition `json:"tools,omitempty"`
	// Catalog URNs of artifacts the agent produces
	Artifacts []string `json:"artifacts,omitempty"`
	// Confidence scoring module names to apply during execution
	ConfidenceConfigs []string `json:"confidence_configs,omitempty"`
	// LLM temperature
	Temperature interface{} `json:"temperature,omitempty"`
	// Maximum tokens in response
	MaxTokens *int64 `json:"max_tokens,omitempty"`
	// Tags for categorization
	Tags []string `json:"tags,omitempty"`
	// UI icon identifier
	Icon *string `json:"icon,omitempty"`
	// Inline execution policy constraints (datasources, tools)
	ExecutionPolicy *ExecutionPolicy `json:"execution_policy,omitempty"`
	// IDs of stored ExecutionPolicies to compose
	ExecutionPolicyIds []string `json:"execution_policy_ids,omitempty"`
}

// TemperatureFloat64 returns Temperature as a float64; ok is false when it is unset.
func (m UpdateAgentDefinitionRequest) TemperatureFloat64() (value float64, ok bool) {
	return NumberAsFloat64(m.Temperature)
}

// UpdateAgentDefinitionResponse Response model for updating an agent definition.
type UpdateAgentDefinitionResponse struct {
	// New agent definition ID
	Id string `json:"id"`
	// Catalog URN for the new version
	CatalogUrn string `json:"catalog_urn"`
	// New version number
	Version string `json:"version"`
}

// UpdateAgentDeploymentRequest Only the fields sent change.
type UpdateAgentDeploymentRequest struct {
	Name *string `json:"name,omitempty"`
	// Repoint the deployment to this version.
	VersionId *string `json:"version_id,omitempty"`
	Description *string `json:"description,omitempty"`
	SessionDefaults map[string]interface{} `json:"session_defaults,omitempty"`
	ExecutionPolicyIds []string `json:"execution_policy_ids,omitempty"`
	ExecutionPolicy map[string]interface{} `json:"execution_policy,omitempty"`
	Enabled *bool `json:"enabled,omitempty"`
	ChangeNote *string `json:"change_note,omitempty"`
}

// UpdateArtifactSchemaResponse represents the UpdateArtifactSchemaResponse type.
type UpdateArtifactSchemaResponse struct {
	Id string `json:"id"`
	Version string `json:"version"`
}

// UpdateBatchDefinitionRequest Patch a BatchDefinition; the service forks a new version row.
type UpdateBatchDefinitionRequest struct {
	Name *string `json:"name,omitempty"`
	// If set, re-resolves and re-pins the agent spec
	AgentId *string `json:"agent_id,omitempty"`
	InputDatasourceId *string `json:"input_datasource_id,omitempty"`
	Filters *BatchDefinitionFilters `json:"filters,omitempty"`
	OutputDatasourceId *string `json:"output_datasource_id,omitempty"`
	UserMessage *string `json:"user_message,omitempty"`
	Concurrency *int64 `json:"concurrency,omitempty"`
	RetryLimit *int64 `json:"retry_limit,omitempty"`
	Description *string `json:"description,omitempty"`
	// Inline execution policy constraints (datasources, tools)
	ExecutionPolicy *ExecutionPolicy `json:"execution_policy,omitempty"`
	// IDs of stored ExecutionPolicies to compose
	ExecutionPolicyIds []string `json:"execution_policy_ids,omitempty"`
	// If set, changes the batch mode between 'extract' and 'transform'. A definition can't be switched into or out of 'unified'.
	Mode *string `json:"mode,omitempty"`
	// 'extract' and 'transform' modes only: time limit for one attempt at the whole item, in seconds (60-21600). Null = the default (24 hours). Unified definitions use attempt_timeout_seconds instead; item_timeout_seconds on a unified definition is a 422. Cannot be reset to null via update.
	ItemTimeoutSeconds *int64 `json:"item_timeout_seconds,omitempty"`
	// Unified mode only. Time limit for one attempt of one unit: the whole file for a single-file item, one sheet for a workbook. The same limit applies to items and sheets, and each retry is a new attempt with its own limit. Default 86,400 s (1 day). Replaces item_timeout_seconds on unified definitions. In seconds (60-604800); null = the default. Omitted = keep the current value; cannot be reset to null via update.
	AttemptTimeoutSeconds *int64 `json:"attempt_timeout_seconds,omitempty"`
	// Unified mode only: URN of a new target artifact; writes a new version of both agents. The artifact describes ONE record. Each output file (one per input file) is a list of records: 0, 1 or N, always a list. If the artifact's top level is already an array, its `items` is used as the record and the create/update response carries a warning.
	ArtifactUrn *string `json:"artifact_urn,omitempty"`
	// Unified mode only: new guidance; writes a new version of both agents. An empty string removes the guidance.
	GuidancePrompt *string `json:"guidance_prompt,omitempty"`
	// Unified mode only. Trigger: an item (input file) yields no usable records (the run was clean but produced zero records, or every field of every record is empty). When true (default): the item fails, with a fatal 'no_records_extracted' issue, or 'empty_input' when every sheet of the file is blank. When false: the item succeeds with an 'empty_output' / 'empty_input' warning. Omitted = keep the current value.
	FailItemOnNoRecords *bool `json:"fail_item_on_no_records,omitempty"`
	// Unified mode only. Trigger: a non-blank sheet of a structured file yields no usable records. When true: the item fails with a fatal 'no_records_extracted' issue naming the sheet. When false (default): the item carries a per-sheet warning instead. Blank sheets never fail an item on their own. Omitted = keep the current value.
	FailItemOnSubItemNoRecords *bool `json:"fail_item_on_sub_item_no_records,omitempty"`
	// Unified mode only. Trigger: a sheet of a workbook fails (any 'process_failed' cause). When true (default, the behaviour before this setting existed): the item fails and the other sheets' outputs are removed. When false: the other sheets' outputs are kept and the item succeeds; the failed sheet is reported as a sheet-level error (code 'sub_item_failed', severity 'error', with the sheet name and its error message). If every sheet fails, the item fails either way. Omitted = keep the current value.
	FailItemOnSubItemError *bool `json:"fail_item_on_sub_item_error,omitempty"`
	// Unified mode only, and only for structured inputs (CSV, TSV, JSON, JSONL, XLSX, XLS, Parquet: the files that go to the transform agent). Trigger: a source row that the extraction treats as a record has no value in the source for one of the artifact's required fields. When true (default, the behaviour before this setting existed): the sheet or file holding that row fails (a failed sheet is then handled by fail_item_on_sub_item_error). When false: such rows are left out of the output and listed for review (an audit file next to the output and a 'source_missing_required_values' warning). A required value that is present in the source but missing from the output is always an error, whatever this setting. On unstructured inputs (PDFs and other files that go to the extract agent) a missing required value is always a failure; this setting does not apply to them. Omitted = keep the current value.
	FailOnSourceMissingRequiredValues *bool `json:"fail_on_source_missing_required_values,omitempty"`
	// Unified mode only. Trigger: a workbook has hidden or very-hidden sheets. When true (default): those sheets are skipped (not transformed, no output file) and the item carries a 'hidden_sub_items_skipped' warning (category 'input', severity 'info') listing them. When false: hidden sheets are transformed like visible ones. Omitted = keep the current value.
	SkipHiddenSubItems *bool `json:"skip_hidden_sub_items,omitempty"`
	// Unified mode only. Confidence scoring modules run on this definition's items, by module name, like an agent's `confidence_configs`. A unified definition can run 'artifact_extraction_quality' (scores the records extracted from unstructured files) and 'field_extraction_quality' (scores the output of structured files); each module scores only the files it applies to. `[]` = no confidence scoring. The list of confidence scoring modules says which ones an environment has and, in `unified_batch_route`, which files each one scores in a unified batch. Omitted = keep the current list; a different list writes a new version of both agents.
	ConfidenceConfigs []string `json:"confidence_configs,omitempty"`
	// Deprecated: removed from the API; ignored and not sent. Scheduled batch definitions were removed.
	RecurrenceCron *string `json:"-"`
}

// UpdateBatchDefinitionResponse New version metadata returned after a successful update fork.
type UpdateBatchDefinitionResponse struct {
	Id string `json:"id"`
	CatalogUrn string `json:"catalog_urn"`
	Version string `json:"version"`
	// Unified mode: id of the extract agent version the new definition pins (a new version only when artifact_urn, guidance_prompt or confidence_configs changed); null for other modes.
	ExtractAgentId *string `json:"extract_agent_id,omitempty"`
	// Unified mode: id of the transform agent version the new definition pins (a new version only when artifact_urn, guidance_prompt or confidence_configs changed); null for other modes.
	TransformAgentId *string `json:"transform_agent_id,omitempty"`
	// Non-blocking warnings about the new definition. Any mode: concurrency is above the organization's batch concurrency limit (the batch will run at most that many items at once). Unified mode also: the output datasource is the input datasource, or the target artifact is already a list.
	Warnings []string `json:"warnings,omitempty"`
}

// UpdateExecutionPolicyRequest UpdateExecutionPolicyRequest
type UpdateExecutionPolicyRequest struct {
	// Updated policy name
	Name *string `json:"name,omitempty"`
	// Updated description
	Description *string `json:"description,omitempty"`
	// Updated ExecutionPolicy payload
	ExecutionPolicy *ExecutionPolicy `json:"execution_policy,omitempty"`
}

// UpdateTagColumnsRequest Bulk update of column descriptions on a single table.
type UpdateTagColumnsRequest struct {
	// One entry per column to update on the target table
	Columns []TagColumnUpdateItem `json:"columns"`
}

// UpdateTagTablesRequest Bulk update of table descriptions on a datasource.
type UpdateTagTablesRequest struct {
	// One entry per table to update
	Tables []TagTableUpdateItem `json:"tables"`
}

// UploadFileResult What happened to one file of an upload.
type UploadFileResult struct {
	// Name of the file as it was uploaded
	Filename string `json:"filename"`
	// `pending`, `processing`, `completed` or `failed`. An open set
	Status string `json:"status"`
	// Why the file was not stored, when it failed
	Error *string `json:"error,omitempty"`
	// Size of the file in bytes
	Size *int64 `json:"size,omitempty"`
	// ISO 8601 timestamp when the file finished
	CompletedAt *string `json:"completed_at,omitempty"`
}

// UploadHistoryResponse A datasource's past uploads, newest first.
type UploadHistoryResponse struct {
	// ID of the datasource
	DatasourceId string `json:"datasource_id"`
	// Past uploads, newest first, up to `limit`
	Items []UploadSummary `json:"items"`
}

// UploadStatusResponse An upload and the result of each of its files.
type UploadStatusResponse struct {
	// Identifier of the upload
	UploadId string `json:"upload_id"`
	// ID of the datasource the files were uploaded to
	DatasourceId string `json:"datasource_id"`
	// `pending`, `processing`, `completed`, `failed` or `cancelled`. An open set
	Status string `json:"status"`
	// True once the upload has finished, whatever its outcome
	IsComplete *bool `json:"is_complete,omitempty"`
	// ISO 8601 timestamp when the upload started
	CreatedAt *string `json:"created_at,omitempty"`
	// ISO 8601 timestamp when the upload finished
	CompletedAt *string `json:"completed_at,omitempty"`
	// Files in the upload
	TotalFiles *int64 `json:"total_files,omitempty"`
	// Files of the upload that have been stored
	FilesComplete *int64 `json:"files_complete,omitempty"`
	// Why the upload as a whole failed, when it did
	Error *string `json:"error,omitempty"`
	// Each file of the upload and its result
	Files []UploadFileResult `json:"files,omitempty"`
	// The files that were not stored, with the reason
	FailedFiles []FailedFile `json:"failed_files,omitempty"`
}

// UploadSummary One past upload to a datasource.
type UploadSummary struct {
	// Identifier of the upload — read its per-file results at GET /datasources/{id}/uploads/{upload_id}
	UploadId string `json:"upload_id"`
	// `pending`, `processing`, `completed`, `failed` or `cancelled`. An open set
	Status string `json:"status"`
	// ISO 8601 timestamp when the upload started
	CreatedAt *string `json:"created_at,omitempty"`
	// ISO 8601 timestamp when the upload finished
	CompletedAt *string `json:"completed_at,omitempty"`
	// Files in the upload
	TotalFiles *int64 `json:"total_files,omitempty"`
	// Files of the upload that were processed
	ProcessedFiles *int64 `json:"processed_files,omitempty"`
	// Total size of the upload in bytes
	TotalBytes *int64 `json:"total_bytes,omitempty"`
	// Why the upload as a whole failed, when it did
	Error *string `json:"error,omitempty"`
}

// WebCrawlConnector Connect to a website for crawling.
type WebCrawlConnector struct {
	// Starting URL for the crawl
	BaseUrl string `json:"base_url"`
	// Enable JavaScript rendering
	JavascriptRender *bool `json:"javascript_render,omitempty"`
	// Per-domain include/exclude rules. If omitted, the crawler stays on the base_url's domain
	Domains []WebDomain `json:"domains,omitempty"`
}

// ConnectedEvent A server-sent event indicating the stream connection has been established
type ConnectedEvent struct {
	Event string `json:"event"`
	Data string `json:"data"`
}

// StatusEvent A server-sent event containing an agent status update
type StatusEvent struct {
	Event string `json:"event"`
	Data string `json:"data"`
}

// ToolCallEvent A server-sent event indicating the agent is calling a tool
type ToolCallEvent struct {
	Event string `json:"event"`
	Data string `json:"data"`
}

// ToolResultEvent A server-sent event containing the result of a tool call
type ToolResultEvent struct {
	Event string `json:"event"`
	Data string `json:"data"`
}

// PartialResponseEvent A server-sent event containing an incremental response from the agent
type PartialResponseEvent struct {
	Event string `json:"event"`
	Data string `json:"data"`
}

// PartialDeltaJsonEvent A server-sent event carrying an incremental raw JSON string fragment of the agent's response. Concatenate `data.content` across events in sequence order to rebuild the full JSON payload (the same object delivered whole in the terminal completion event).
type PartialDeltaJsonEvent struct {
	Event string `json:"event"`
	Data string `json:"data"`
}

// CompletionEvent A server-sent event containing the final complete response from the agent, sent once at the end of the stream
type CompletionEvent struct {
	Event string `json:"event"`
	Data string `json:"data"`
}

// ParseStructuredDocument The final output of the pipeline: a fully structured document.
type ParseStructuredDocument struct {
	// Aggregate confidence scores across all pages.
	Confidence ParseConfidenceScores `json:"confidence"`
	// Detected input format (e.g. "pdf", "docx", "markdown"). `None` for documents processed before this field was added.
	Format *string `json:"format,omitempty"`
	// Total GPU inference time in milliseconds across all stages (layout detection + table encoder + table decoder + OCR). Zero for non-PDF formats that don't use the ML pipeline.
	GpuMs *int64 `json:"gpu_ms,omitempty"`
	// Number of pages in the source document.
	NumPages int64 `json:"num_pages"`
	// Number of pages that required OCR (had no extractable text).
	OcrPages *int64 `json:"ocr_pages,omitempty"`
	// Number of pages where orientation detection applied a non-zero rotation.
	OrientationPages *int64 `json:"orientation_pages,omitempty"`
	// Per-page structured content.
	Pages []ParseStructuredPage `json:"pages"`
	// Number of regions dispatched to remote endpoints (charts, formulas, seals).
	RemoteRegions *int64 `json:"remote_regions,omitempty"`
}

// ParseAffineFit Linear fit `value = slope * pixel_pos + intercept` (on log10(value) for Log10, on unix-timestamp for DateTime). `r_squared` retained to warn on weak fits.
type ParseAffineFit struct {
	Intercept float64 `json:"intercept"`
	RSquared float64 `json:"r_squared"`
	Slope float64 `json:"slope"`
}

// ParseAxisCalibration represents the ParseAxisCalibration type.
type ParseAxisCalibration struct {
	DataRange []float64 `json:"data_range"`
	PixelToData ParseAffineFit `json:"pixel_to_data"`
	Scale ParseAxisScale `json:"scale"`
	Ticks []ParseTickMark `json:"ticks"`
	Title *string `json:"title,omitempty"`
	Unit *string `json:"unit,omitempty"`
}

// ParseAxisScale represents the possible values for ParseAxisScale.
type ParseAxisScale string

const (
	ParseAxisScaleLinear ParseAxisScale = "Linear"
	ParseAxisScaleLog10 ParseAxisScale = "Log10"
	ParseAxisScaleCategorical ParseAxisScale = "Categorical"
	ParseAxisScaleDateTime ParseAxisScale = "DateTime"
)

// ParseBBox Axis-aligned bounding box.
type ParseBBox struct {
	X0 float64 `json:"x0"`
	X1 float64 `json:"x1"`
	Y0 float64 `json:"y0"`
	Y1 float64 `json:"y1"`
}

// ParseChartData represents the ParseChartData type.
type ParseChartData struct {
	Categories []string `json:"categories"`
	ChartType ParseChartType `json:"chart_type"`
	Modality ParseModality `json:"modality"`
	OverallConfidence float64 `json:"overall_confidence"`
	PlotArea ParseDualBBox `json:"plot_area"`
	Series []ParseSeries `json:"series"`
	Title *string `json:"title,omitempty"`
	Warnings []string `json:"warnings"`
	XAxis ParseAxisCalibration `json:"x_axis"`
	YAxisLeft *ParseAxisCalibration `json:"y_axis_left,omitempty"`
	YAxisRight *ParseAxisCalibration `json:"y_axis_right,omitempty"`
}

// ParseChartText One recognized text run on a chart, with dual-space position and provenance.
type ParseChartText struct {
	Bbox ParseDualBBox `json:"bbox"`
	Confidence float64 `json:"confidence"`
	Source ParseChartTextSource `json:"source"`
	Text string `json:"text"`
}

// ParseChartTextSource represents the possible values for ParseChartTextSource.
type ParseChartTextSource string

const (
	ParseChartTextSourcePdfText ParseChartTextSource = "PdfText"
	ParseChartTextSourceOcr ParseChartTextSource = "Ocr"
)

// ParseChartType represents the possible values for ParseChartType.
type ParseChartType string

const (
	ParseChartTypeLine ParseChartType = "Line"
	ParseChartTypeScatter ParseChartType = "Scatter"
	ParseChartTypeBar ParseChartType = "Bar"
	ParseChartTypeArea ParseChartType = "Area"
	ParseChartTypePie ParseChartType = "Pie"
	ParseChartTypeMixed ParseChartType = "Mixed"
	ParseChartTypeUnknown ParseChartType = "Unknown"
)

// ParseConfidenceScores Aggregate confidence scores for the document.
type ParseConfidenceScores struct {
	// Mean layout detection confidence across all elements.
	MeanLayoutConfidence float64 `json:"mean_layout_confidence"`
	// Minimum layout detection confidence across all elements.
	MinLayoutConfidence float64 `json:"min_layout_confidence"`
	// Total number of layout elements detected.
	NumElements int64 `json:"num_elements"`
	// Number of tables recognized.
	NumTables int64 `json:"num_tables"`
}

// ParseDataPoint One digitized data value. `x` is in data units after inversion; when `x_is_category` it is the float index into `ChartData::categories`; for a DateTime axis it is a unix timestamp (seconds).
type ParseDataPoint struct {
	Bbox ParseDualBBox `json:"bbox"`
	Confidence float64 `json:"confidence"`
	Source ParseValueSource `json:"source"`
	X float64 `json:"x"`
	XIsCategory bool `json:"x_is_category"`
	Y float64 `json:"y"`
}

// ParseDocumentElement A single document element (text block, table, figure, etc.) in reading order.
type ParseDocumentElement struct {
	// Bounding box in pixel coordinates (top-left origin). Normalized to [0,1] for annotated export.
	Bbox ParseBBox `json:"bbox"`
	// If this is a Chart element, the digitized plot data.
	ChartData *ParseChartData `json:"chart_data,omitempty"`
	// Confidence score from the layout model.
	Confidence float64 `json:"confidence"`
	// Heading level (1-6) for Title/SectionHeader elements. Determined by font-size clustering: largest font → H1, decreasing → H2-H6. `None` for non-heading elements.
	HeadingLevel *int64 `json:"heading_level,omitempty"`
	// Layout label from the detection model.
	Label ParseLayoutLabel `json:"label"`
	// Recognized text on a Chart region, with positions and provenance. Sibling to `chart_data` so it survives when chart_data is None.
	OcrText []ParseChartText `json:"ocr_text,omitempty"`
	// Position in reading order (0-indexed within page).
	ReadingOrder int64 `json:"reading_order"`
	// If this is a Table element, the recognized table structure.
	Table *ParseTable `json:"table,omitempty"`
	// Text content (assembled from cells within this region).
	Text string `json:"text"`
}

// ParseDualBBox A bbox in both coordinate spaces. `pixel` = rendered-image space (top-left origin); `pdf` = page points (bottom-left origin, BOTTOMLEFT).
type ParseDualBBox struct {
	Pdf ParseBBox `json:"pdf"`
	Pixel ParseBBox `json:"pixel"`
}

// ParseLayoutLabel represents the possible values for ParseLayoutLabel.
type ParseLayoutLabel string

const (
	ParseLayoutLabelCaption ParseLayoutLabel = "Caption"
	ParseLayoutLabelChart ParseLayoutLabel = "Chart"
	ParseLayoutLabelFootnote ParseLayoutLabel = "Footnote"
	ParseLayoutLabelFormula ParseLayoutLabel = "Formula"
	ParseLayoutLabelListItem ParseLayoutLabel = "ListItem"
	ParseLayoutLabelPageFooter ParseLayoutLabel = "PageFooter"
	ParseLayoutLabelPageHeader ParseLayoutLabel = "PageHeader"
	ParseLayoutLabelPicture ParseLayoutLabel = "Picture"
	ParseLayoutLabelSeal ParseLayoutLabel = "Seal"
	ParseLayoutLabelSectionHeader ParseLayoutLabel = "SectionHeader"
	ParseLayoutLabelTable ParseLayoutLabel = "Table"
	ParseLayoutLabelText ParseLayoutLabel = "Text"
	ParseLayoutLabelTitle ParseLayoutLabel = "Title"
	ParseLayoutLabelDocumentIndex ParseLayoutLabel = "DocumentIndex"
	ParseLayoutLabelCode ParseLayoutLabel = "Code"
	ParseLayoutLabelCheckboxSelected ParseLayoutLabel = "CheckboxSelected"
	ParseLayoutLabelCheckboxUnselected ParseLayoutLabel = "CheckboxUnselected"
	ParseLayoutLabelForm ParseLayoutLabel = "Form"
	ParseLayoutLabelKeyValueRegion ParseLayoutLabel = "KeyValueRegion"
)

// ParseModality represents the possible values for ParseModality.
type ParseModality string

const (
	ParseModalityVector ParseModality = "Vector"
	ParseModalityRaster ParseModality = "Raster"
)

// ParseSeries represents the ParseSeries type.
type ParseSeries struct {
	Color []int64 `json:"color,omitempty"`
	// PDF dash array identifying the series alongside color. `Some(vec![])` = solid. Distinguishes monochrome series (Apple 10-K case). `None` = unknown (raster).
	DashPattern []float64 `json:"dash_pattern,omitempty"`
	Name *string `json:"name,omitempty"`
	Points []ParseDataPoint `json:"points"`
	Style ParseSeriesStyle `json:"style"`
	YAxis ParseYAxisRef `json:"y_axis"`
}

// ParseSeriesStyle represents the possible values for ParseSeriesStyle.
type ParseSeriesStyle string

const (
	ParseSeriesStyleLine ParseSeriesStyle = "Line"
	ParseSeriesStyleScatter ParseSeriesStyle = "Scatter"
	ParseSeriesStyleBar ParseSeriesStyle = "Bar"
	ParseSeriesStyleArea ParseSeriesStyle = "Area"
	ParseSeriesStylePieSlice ParseSeriesStyle = "PieSlice"
)

// ParseStructuredPage Structured content for a single page.
type ParseStructuredPage struct {
	// Document elements in reading order.
	Elements []ParseDocumentElement `json:"elements"`
	// The page number printed on the mini-page itself ("Page 62"): read off the page by the grid detector when legible, inferred from the confirmed reading order when obscured.
	ExtractedPageNo *int64 `json:"extracted_page_no,omitempty"`
	// Image dimensions in pixels (if a page image was provided).
	ImageSize []int64 `json:"image_size,omitempty"`
	// Whether OCR was applied to this page.
	OcrApplied *bool `json:"ocr_applied,omitempty"`
	// Adaptive OCR rendering DPI used for this page (150-600, computed from page size). Only present when OCR was applied.
	OcrDpi *int64 `json:"ocr_dpi,omitempty"`
	// OCR detection signal breakdown (e.g. "enc=0.85(majority_bad), font=0.15(rich_fonts), ...").
	OcrReason *string `json:"ocr_reason,omitempty"`
	// OCR detection composite score (0.0 = definitely has text, 1.0 = definitely needs OCR). Present even when OCR was not applied.
	OcrScore *float64 `json:"ocr_score,omitempty"`
	// Orientation correction applied to this page in degrees (0, 90, 180, 270). 0 means no correction was needed or orientation detection was disabled.
	OrientationDegrees *int64 `json:"orientation_degrees,omitempty"`
	// Page dimensions in PDF points (bottom-left origin).
	PageBbox ParseBBox `json:"page_bbox"`
	// Page number (0-indexed).
	PageNumber int64 `json:"page_number"`
	// 0-based index of the physical PDF page this output page came from.
	PhysicalPage *int64 `json:"physical_page,omitempty"`
	// Which grid cell of the physical page this output page is, numbered in reading order.
	Quadrant *int64 `json:"quadrant,omitempty"`
	// Rectangle this output page occupies on the physical page, in the physical page's coordinate space. The viewer uses this to reassemble split pages onto the source PDF.
	SheetRect *ParseBBox `json:"sheet_rect,omitempty"`
	// Present when the page was detected as a line-numbered legal transcript. The gutter numbers are stripped from body text and kept here so page:line citations remain resolvable.
	TranscriptLines []ParseTranscriptLine `json:"transcript_lines,omitempty"`
}

// ParseTable A recognized table structure on a page. Produced by the table structure recognition model (TableFormer via ONNX).
type ParseTable struct {
	// Bounding box of the entire table.
	Bbox ParseBBox `json:"bbox"`
	// Table cells (not to be confused with TextCell — these are table grid cells).
	Cells []ParseTableCell `json:"cells"`
	// Number of columns.
	NumCols int64 `json:"num_cols"`
	// Number of rows.
	NumRows int64 `json:"num_rows"`
	// Page number this table belongs to (0-indexed).
	PageNumber int64 `json:"page_number"`
}

// ParseTableCell A single cell in a recognized table.
type ParseTableCell struct {
	// Bounding box of this table cell.
	Bbox ParseBBox `json:"bbox"`
	// Column index (0-indexed).
	Col int64 `json:"col"`
	// Number of columns this cell spans (1 = no spanning).
	ColSpan int64 `json:"col_span"`
	// Whether this is a header cell.
	IsHeader bool `json:"is_header"`
	// Row index (0-indexed).
	Row int64 `json:"row"`
	// Number of rows this cell spans (1 = no spanning).
	RowSpan int64 `json:"row_span"`
	// Text content of this cell (assembled from text cells within the bbox).
	Text string `json:"text"`
}

// ParseTickMark represents the ParseTickMark type.
type ParseTickMark struct {
	LabelBbox ParseDualBBox `json:"label_bbox"`
	PixelPos float64 `json:"pixel_pos"`
	Source ParseValueSource `json:"source"`
	Value float64 `json:"value"`
}

// ParseTranscriptLine A transcript gutter line number stripped from the text flow.
type ParseTranscriptLine struct {
	// Bounding box of the number in pixel coordinates (top-left origin).
	Bbox ParseBBox `json:"bbox"`
	// The printed line number (1-25/26).
	Number int64 `json:"number"`
}

// ParseValueSource represents the possible values for ParseValueSource.
type ParseValueSource string

const (
	ParseValueSourceVectorPath ParseValueSource = "VectorPath"
	ParseValueSourceRasterMask ParseValueSource = "RasterMask"
	ParseValueSourceRasterMarker ParseValueSource = "RasterMarker"
	ParseValueSourceVlmAdjudicated ParseValueSource = "VlmAdjudicated"
)

// ParseYAxisRef represents the possible values for ParseYAxisRef.
type ParseYAxisRef string

const (
	ParseYAxisRefLeft ParseYAxisRef = "Left"
	ParseYAxisRefRight ParseYAxisRef = "Right"
	ParseYAxisRefAmbiguous ParseYAxisRef = "Ambiguous"
)

// ContentItem A single file in a datasource's content store.
type ContentItem struct {
	// Filename
	Name string `json:"name"`
	// Object-storage path to the file relative to the datasource
	Path string `json:"path"`
	// Object kind reported by storage (e.g. 'file', 'directory')
	Type *string `json:"type,omitempty"`
	// File size in bytes
	Size *int64 `json:"size,omitempty"`
	// MIME type of the file
	MediaType *string `json:"media_type,omitempty"`
	// ISO 8601 timestamp of last modification in object storage
	LastModified *string `json:"last_modified,omitempty"`
	// Object-storage ETag for the file
	Etag *string `json:"etag,omitempty"`
}

// ListContentResponse Paginated list of files in a datasource's content store.
type ListContentResponse struct {
	// Page of content items
	Items []ContentItem `json:"items"`
	// Pass to the next request as `continuation_token` to fetch the next page. Null when there are no more pages
	ContinuationToken *string `json:"continuation_token,omitempty"`
}

// UploadContentResponse Result of an async upload — files are accepted and streamed asynchronously.
type UploadContentResponse struct {
	// True if the upload was accepted for processing
	Success bool `json:"success"`
	// Human-readable status message
	Message string `json:"message"`
	// ID of the datasource the files were uploaded to (created on the fly if `name` was supplied)
	DatasourceId string `json:"datasource_id"`
	// Identifier for this upload batch — use with the SSE stream to track progress
	UploadId string `json:"upload_id"`
	// Server-sent-events URL to stream upload progress until 'stream_complete'
	SseUrl string `json:"sse_url"`
	// Number of files the server expects to process for this upload
	EstimatedFiles *int64 `json:"estimated_files,omitempty"`
	// Total estimated size of the upload in bytes
	EstimatedSize *int64 `json:"estimated_size,omitempty"`
}

// UpdateDataElementRequest Body for updating a data element. Omit a field to leave it unchanged.
type UpdateDataElementRequest struct {
	// Updated name
	Name *string `json:"name,omitempty"`
	// Updated description
	Description *string `json:"description,omitempty"`
	// Metadata key-value pairs — replaces all existing metadata
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// DeleteDatasourceResponse Result of deleting a datasource.
type DeleteDatasourceResponse struct {
	// ID of the datasource that was deleted
	Id string `json:"id"`
}

// ParsePriority represents the possible values for ParsePriority.
type ParsePriority string

const (
	ParsePriorityStandard ParsePriority = "standard"
	ParsePriorityLow ParsePriority = "low"
)

// UpdateDatasourceRequest Body for updating a datasource. Omit a field to leave it unchanged.
type UpdateDatasourceRequest struct {
	// Updated datasource name
	Name *string `json:"name,omitempty"`
	// Updated description
	Description *string `json:"description,omitempty"`
	// New connection configuration. Only allowed until the datasource has data elements — after that the request fails with 409. Omit to leave the connection unchanged
	Connector *ConnectorConfig `json:"connector,omitempty"`
	// Metadata extraction config — if changed, re-extraction triggers automatically
	MetadataConfig *MetadataConfigRequest `json:"metadata_config,omitempty"`
	// Table and column descriptions to update (structured datasources only)
	Tables []TableDescriptionUpdate `json:"tables,omitempty"`
	// Parse priority for this datasource's ingests — 'low' or 'standard'
	ParsePriority *ParsePriority `json:"parse_priority,omitempty"`
	// How often to re-sync: 'manual', 'hourly', 'daily', 'weekly', 'monthly', or a 5-field cron expression (minute hour day-of-month month day-of-week, e.g. '0 6 * * 1' for Mondays at 06:00). The daily, weekly and monthly keywords run at the time of this request; use cron to pick the time. Omit to leave the schedule unchanged
	SyncSchedule *string `json:"sync_schedule,omitempty"`
}

// WebDomain An allowed domain for a web-crawl datasource, with include/exclude URL patterns.
type WebDomain struct {
	// Domain to crawl (e.g. example.com)
	Domain string `json:"domain"`
	// Regex URL pattern to include
	IncludePattern string `json:"include_pattern"`
	// Regex URL pattern to exclude
	ExcludePattern *string `json:"exclude_pattern,omitempty"`
}

// ListMetadataModelCatalogResponse List of available metadata-extraction models in the catalog.
type ListMetadataModelCatalogResponse struct {
	// Catalog entries visible to the caller, filtered by the optional scope query param
	Models []MetadataModelCatalogEntry `json:"models"`
}

// MetadataModelCatalogEntry A pre-built metadata extraction model from the catalog, selectable by model_id.
type MetadataModelCatalogEntry struct {
	// Stable ID used to reference this model when configuring a datasource
	ModelId string `json:"model_id"`
	// Human-readable model name
	Name string `json:"name"`
	// What this model is designed to extract
	Description *string `json:"description,omitempty"`
	// Visibility of the model (e.g. 'global', 'customer', 'project')
	Scope string `json:"scope"`
	// Field definitions this model extracts
	Fields []MetadataField `json:"fields"`
}

// UpdateBatchExecutionRequest Runtime-only patch fields. Removed from the API with updateExecutionById.
//
// Deprecated: removed from the API; kept for code written against earlier versions.
type UpdateBatchExecutionRequest struct {
	// Execution status
	Status *string `json:"status,omitempty"`
	// Execution end time
	EndTime *time.Time `json:"end_time,omitempty"`
	// Total items in batch
	TotalItems *int64 `json:"total_items,omitempty"`
	// Number of succeeded items
	Succeeded *int64 `json:"succeeded,omitempty"`
	// Number of failed items
	Failed *int64 `json:"failed,omitempty"`
	// Output datasource ID
	OutputDatasourceId *string `json:"output_datasource_id,omitempty"`
	// Per-item results
	Items []map[string]interface{} `json:"items,omitempty"`
	// Overall error message
	Error *string `json:"error,omitempty"`
	AdditionalProperties map[string]interface{} `json:"additional_properties,omitempty"`
}

// BodyUploadContent represents the Body_uploadContent type.
type BodyUploadContent struct {
	// One or more files to upload
	Files [][]byte `json:"files"`
}

// BodyUploadAndListContent represents the Body_uploadAndListContent type.
type BodyUploadAndListContent struct {
	// One or more files to upload
	Files [][]byte `json:"files"`
}

// BodySubmitDeepTransform represents the Body_submitDeepTransform type.
type BodySubmitDeepTransform struct {
	// Document file to extract from
	File []byte `json:"file"`
	// JSON Schema (as a JSON string) of the entities to extract
	Schema string `json:"schema"`
	// Name of the root entity in the schema. Optional: resolved from the schema's title or inferred when omitted.
	RootName *string `json:"root_name,omitempty"`
	// Optional domain guidance for the extraction
	Guidance *string `json:"guidance,omitempty"`
	// Optional cap on the number of pages to process
	MaxPages *int64 `json:"max_pages,omitempty"`
}

// BodyParseDocument represents the Body_parseDocument type.
type BodyParseDocument struct {
	// The document file to parse
	File []byte `json:"file"`
}

// BodyProcessDocument represents the Body_processDocument type.
type BodyProcessDocument struct {
	// The document file to process
	File []byte `json:"file"`
}

// BodyTransformDocument represents the Body_transformDocument type.
type BodyTransformDocument struct {
	// Document file to transform
	File []byte `json:"file"`
	// JSON Schema dict (as JSON string) or schema name/ID
	ArtifactSchema string `json:"artifact_schema"`
	// LLM model override
	Model *string `json:"model,omitempty"`
	// Extraction instructions override
	Prompt *string `json:"prompt,omitempty"`
	// Prompt template reference
	PromptId *string `json:"prompt_id,omitempty"`
	// Max wait time in seconds (sync only)
	TimeoutSeconds *int64 `json:"timeout_seconds,omitempty"`
}

// BodySubmitDocumentTransform represents the Body_submitDocumentTransform type.
type BodySubmitDocumentTransform struct {
	// Document file to transform
	File []byte `json:"file"`
	// JSON Schema dict (as JSON string) or schema name/ID
	ArtifactSchema string `json:"artifact_schema"`
	// LLM model override
	Model *string `json:"model,omitempty"`
	// Extraction instructions override
	Prompt *string `json:"prompt,omitempty"`
	// Prompt template reference
	PromptId *string `json:"prompt_id,omitempty"`
	// Max wait time in seconds (sync only)
	TimeoutSeconds *int64 `json:"timeout_seconds,omitempty"`
}
