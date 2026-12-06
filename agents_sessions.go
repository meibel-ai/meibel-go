package v2

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"time"
)

// AgentsSessionsService handles AgentsSessions operations.
type AgentsSessionsService struct {
	client *MeibelClient
}

// AgentsSessionsListOptions contains optional parameters for List.
type AgentsSessionsListOptions struct {
	// Number of items to skip
	Offset *int64
	// Maximum number of items to return
	Limit *int64
	// Field to sort by: start_time, status
	SortBy *string
	// Sort order: asc or desc
	SortOrder *string
	// Filter by execution status: RUNNING, COMPLETED, FAILED, CANCELED, TERMINATED
	Status *string
}

// AgentsSessionsListAgentByIdOptions contains optional parameters for ListAgentById.
type AgentsSessionsListAgentByIdOptions struct {
	// all; latest (sessions on no deployment); or tests (builder tests and Try)
	Where *string
	// Only sessions on this deployment, by name
	Deployment *string
	// Only sessions started at or after this time
	Since *time.Time
	// Number of items to skip
	Offset *int64
	// Maximum number of items to return
	Limit *int64
	// Field to sort by: start_time, status, last_message_at
	SortBy *string
	// Sort order: asc or desc
	SortOrder *string
}

// CreateByName Create Session By Name
//
// **Deprecated.** Use `POST /agents/id/{agent_id}/sessions` instead. See the migration guide: https://docs.meibel.ai/api-reference/guides/migrate-agents-permanent-id
// 
// Start a session against the latest published version of an agent by name.
// 
// Resolves the current latest published version at runtime — callers do not need to track a specific agent ID or version. Returns 404 if no published version exists for the given agent name.
//
// Deprecated: CreateByName is deprecated. Use CreateById instead.
func (s *AgentsSessionsService) CreateByName(ctx context.Context, name string, body *CreateSessionRequest) (*CreateSessionResponse, error) {
	path := "/agents/name/" + fmt.Sprintf("%v", name) + "/sessions"

	var result CreateSessionResponse
	err := s.client.http.Do(ctx, RequestOptions{
		Method: "POST",
		Path:   path,
		Body:   body,
	}, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// List List Sessions
//
// **Deprecated.** Use `GET /agents/id/{agent_id}/sessions` instead. See the migration guide: https://docs.meibel.ai/api-reference/guides/migrate-agents-permanent-id
// 
// Sessions of one version (by version id).
//
// Deprecated: List is deprecated. Use ListAgentById instead.
func (s *AgentsSessionsService) List(ctx context.Context, agentId string, opts *AgentsSessionsListOptions) *PageIterator[SessionSummary] {
	path := "/agents/" + fmt.Sprintf("%v", agentId) + "/sessions"
	query := url.Values{}
	if opts != nil && opts.Offset != nil {
		query.Set("offset", FormValue(*opts.Offset))
	}
	if opts != nil && opts.Limit != nil {
		query.Set("limit", FormValue(*opts.Limit))
	}
	if opts != nil && opts.SortBy != nil {
		query.Set("sort_by", FormValue(*opts.SortBy))
	}
	if opts != nil && opts.SortOrder != nil {
		query.Set("sort_order", FormValue(*opts.SortOrder))
	}
	if opts != nil && opts.Status != nil {
		query.Set("status", FormValue(*opts.Status))
	}

	return NewPageIterator(func(ctx context.Context, cursor string) (*Page[SessionSummary], error) {
		if cursor != "" {
			query.Set("offset", cursor)
		}

		var resp struct {
			Data []SessionSummary `json:"data"`
			NextCursor string `json:"next_cursor"`
		}

		err := s.client.http.Do(ctx, RequestOptions{
			Method: "GET",
			Path:   path,
			Query:  query,
		}, &resp)
		if err != nil {
			return nil, err
		}

		return &Page[SessionSummary]{
			Items:      resp.Data,
			NextCursor: resp.NextCursor,
		}, nil
	})
}

// Create Create Session
//
// **Deprecated.** Use `POST /agents/id/{agent_id}/sessions with "version"` instead. See the migration guide: https://docs.meibel.ai/api-reference/guides/migrate-agents-permanent-id
// 
// Start a session on one version (by version id).
//
// Deprecated: Create is deprecated. Use `POST /agents/id/{agent_id}/sessions with "version"` instead.
func (s *AgentsSessionsService) Create(ctx context.Context, agentId string, body *CreateSessionRequest) (*CreateSessionResponse, error) {
	path := "/agents/" + fmt.Sprintf("%v", agentId) + "/sessions"

	var result CreateSessionResponse
	err := s.client.http.Do(ctx, RequestOptions{
		Method: "POST",
		Path:   path,
		Body:   body,
	}, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// ListAgentById List Agent Sessions By Id
//
// The agent's sessions across all its versions, newest first, with where each ran and who started it.
func (s *AgentsSessionsService) ListAgentById(ctx context.Context, agentId string, opts *AgentsSessionsListAgentByIdOptions) (*AgentSessionsResponse, error) {
	path := "/agents/id/" + fmt.Sprintf("%v", agentId) + "/sessions"
	query := url.Values{}
	if opts != nil && opts.Where != nil {
		query.Set("where", FormValue(*opts.Where))
	}
	if opts != nil && opts.Deployment != nil {
		query.Set("deployment", FormValue(*opts.Deployment))
	}
	if opts != nil && opts.Since != nil {
		query.Set("since", FormValue(*opts.Since))
	}
	if opts != nil && opts.Offset != nil {
		query.Set("offset", FormValue(*opts.Offset))
	}
	if opts != nil && opts.Limit != nil {
		query.Set("limit", FormValue(*opts.Limit))
	}
	if opts != nil && opts.SortBy != nil {
		query.Set("sort_by", FormValue(*opts.SortBy))
	}
	if opts != nil && opts.SortOrder != nil {
		query.Set("sort_order", FormValue(*opts.SortOrder))
	}

	var result AgentSessionsResponse
	err := s.client.http.Do(ctx, RequestOptions{
		Method: "GET",
		Path:   path,
		Query:  query,
	}, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// CreateById Create Session By Id
//
// Start a session with the agent. With a `deployment`, that deployment runs; with a `version` (an
// id, a number or "latest"), that version runs. With neither, the agent's system deployment runs:
// an application's behaviour then changes only when someone deploys. An agent that was never
// deployed has no system deployment, and the call is refused (409 `agent_not_deployed`); pass
// `version: "latest"` to run the newest saved version.
func (s *AgentsSessionsService) CreateById(ctx context.Context, agentId string, body *CreateAgentSessionRequest) (*CreateSessionResponse, error) {
	path := "/agents/id/" + fmt.Sprintf("%v", agentId) + "/sessions"

	var result CreateSessionResponse
	err := s.client.http.Do(ctx, RequestOptions{
		Method: "POST",
		Path:   path,
		Body:   body,
	}, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// SendChatMessage Send Chat Message
//
// DEPRECATED — use `POST /{session_id}/run`. Behavior is identical.
//
// Deprecated: SendChatMessage is deprecated. Use SendRun instead.
func (s *AgentsSessionsService) SendChatMessage(ctx context.Context, sessionId string, body ChatMessageRequest) (*ChatMessageResponse, error) {
	path := "/sessions/" + fmt.Sprintf("%v", sessionId) + "/chat"

	var result ChatMessageResponse
	err := s.client.http.Do(ctx, RequestOptions{
		Method: "POST",
		Path:   path,
		Body:   body,
	}, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// AgentsSessionsSendRunParams is the multipart body of SendRunWithParams. Nil pointers and
// nil slices are left out of the request.
type AgentsSessionsSendRunParams struct {
	// Files is uploaded as the "files" part (optional).
	Files io.Reader
	FilesName string
	UserMessage *string
	TimeoutSeconds *int64
	IncludeThinking *bool
	IncludeToolActivity *bool
	Pages []string
	Include []IncludeOption
}

// SendRun Send a message with optional file attachments and wait for the complete agent run response
//
// Send a message (with optional file attachments) to the session and wait for the
// complete structured response (synchronous). Replaces the deprecated
// `POST /{session_id}/chat` and adds file-upload support (multipart/form-data).
// 
// With `include=outputs` the reply also has `outputs`: the answer with every citation field,
// its turn and its scores (always `pending` or `not_configured` here).
//
// Deprecated: Use SendRunWithParams, which sends optional fields only when set.
func (s *AgentsSessionsService) SendRun(ctx context.Context, sessionId string, body ChatMessageRequest) (*ChatMessageResponse, error) {
	result, err := s.SendRunWithParams(ctx, sessionId, &AgentsSessionsSendRunParams{UserMessage: &body.UserMessage, TimeoutSeconds: body.TimeoutSeconds, IncludeThinking: body.IncludeThinking, IncludeToolActivity: body.IncludeToolActivity})
	if err != nil {
		return nil, err
	}
	var out ChatMessageResponse
	if err := convertJSON(result, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SendRunWithParams Send a message with optional file attachments and wait for the complete agent run response
//
// Send a message (with optional file attachments) to the session and wait for the
// complete structured response (synchronous). Replaces the deprecated
// `POST /{session_id}/chat` and adds file-upload support (multipart/form-data).
// 
// With `include=outputs` the reply also has `outputs`: the answer with every citation field,
// its turn and its scores (always `pending` or `not_configured` here).
func (s *AgentsSessionsService) SendRunWithParams(ctx context.Context, sessionId string, params *AgentsSessionsSendRunParams) (*RunResponseWithOutputs, error) {
	if params == nil {
		params = &AgentsSessionsSendRunParams{}
	}
	files := params.Files
	filesName := params.FilesName
	userMessage := params.UserMessage
	timeoutSeconds := params.TimeoutSeconds
	includeThinking := params.IncludeThinking
	includeToolActivity := params.IncludeToolActivity
	pages := params.Pages
	include := params.Include
	path := "/sessions/" + fmt.Sprintf("%v", sessionId) + "/run"

	formFields := url.Values{}
	if userMessage != nil {
		formFields.Set("user_message", FormValue(*userMessage))
	}
	if timeoutSeconds != nil {
		formFields.Set("timeout_seconds", FormValue(*timeoutSeconds))
	}
	if includeThinking != nil {
		formFields.Set("include_thinking", FormValue(*includeThinking))
	}
	if includeToolActivity != nil {
		formFields.Set("include_tool_activity", FormValue(*includeToolActivity))
	}
	for _, v := range pages {
		formFields.Add("pages", FormValue(v))
	}
	for _, v := range include {
		formFields.Add("include", FormValue(v))
	}

	uploadFields := []UploadField{}
	if files != nil {
		uploadFields = append(uploadFields, UploadField{FieldName: "files", Reader: files, FileName: filesName})
	}

	var result RunResponseWithOutputs
	err := s.client.http.DoUploadForm(ctx, RequestOptions{
		Method: "POST",
		Path:   path,
	}, uploadFields, formFields, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// AgentsSessionsSendChatMessageStreamParams is the multipart body of SendChatMessageStreamWithParams. Nil pointers and
// nil slices are left out of the request.
type AgentsSessionsSendChatMessageStreamParams struct {
	// Files is uploaded as the "files" part (optional).
	Files io.Reader
	FilesName string
	UserMessage *string
	TimeoutSeconds *int64
	IncludeThinking *bool
	IncludeToolActivity *bool
	Pages []string
}

// SendChatMessageStream Send a chat message with file attachments and stream the response via SSE
//
// DEPRECATED — streams accumulated chunks. Use `POST /{session_id}/run/stream`,
// which streams incremental deltas by default. Behavior is unchanged from before.
//
// Deprecated: SendChatMessageStream is deprecated. Use SendRunStream instead.
func (s *AgentsSessionsService) SendChatMessageStream(ctx context.Context, sessionId string, file io.Reader, fileName string, userMessage string, timeoutSeconds int64, includeThinking bool, includeToolActivity bool, files []string) (*EventStream[interface{}], error) {
	var userMessagePtr *string
	if userMessage != "" {
		userMessagePtr = &userMessage
	}
	var timeoutSecondsPtr *int64
	if timeoutSeconds != 0 {
		timeoutSecondsPtr = &timeoutSeconds
	}
	return s.SendChatMessageStreamWithParams(ctx, sessionId, &AgentsSessionsSendChatMessageStreamParams{Files: file, FilesName: fileName, UserMessage: userMessagePtr, TimeoutSeconds: timeoutSecondsPtr, IncludeThinking: &includeThinking, IncludeToolActivity: &includeToolActivity})
}

// SendChatMessageStreamWithParams Send a chat message with file attachments and stream the response via SSE
//
// DEPRECATED — streams accumulated chunks. Use `POST /{session_id}/run/stream`,
// which streams incremental deltas by default. Behavior is unchanged from before.
//
// Deprecated: SendChatMessageStream is deprecated. Use SendRunStream instead.
func (s *AgentsSessionsService) SendChatMessageStreamWithParams(ctx context.Context, sessionId string, params *AgentsSessionsSendChatMessageStreamParams) (*EventStream[interface{}], error) {
	if params == nil {
		params = &AgentsSessionsSendChatMessageStreamParams{}
	}
	files := params.Files
	filesName := params.FilesName
	userMessage := params.UserMessage
	timeoutSeconds := params.TimeoutSeconds
	includeThinking := params.IncludeThinking
	includeToolActivity := params.IncludeToolActivity
	pages := params.Pages
	path := "/sessions/" + fmt.Sprintf("%v", sessionId) + "/chat/stream"

	formFields := url.Values{}
	if userMessage != nil {
		formFields.Set("user_message", FormValue(*userMessage))
	}
	if timeoutSeconds != nil {
		formFields.Set("timeout_seconds", FormValue(*timeoutSeconds))
	}
	if includeThinking != nil {
		formFields.Set("include_thinking", FormValue(*includeThinking))
	}
	if includeToolActivity != nil {
		formFields.Set("include_tool_activity", FormValue(*includeToolActivity))
	}
	for _, v := range pages {
		formFields.Add("pages", FormValue(v))
	}

	uploadFields := []UploadField{}
	if files != nil {
		uploadFields = append(uploadFields, UploadField{FieldName: "files", Reader: files, FileName: filesName})
	}

	resp, err := s.client.http.DoUploadFormStream(ctx, RequestOptions{
		Method: "POST",
		Path:   path,
	}, uploadFields, formFields)
	if err != nil {
		return nil, err
	}
	return JSONEventStream[interface{}](resp), nil
}

// AgentsSessionsSendRunStreamParams is the multipart body of SendRunStreamWithParams. Nil pointers and
// nil slices are left out of the request.
type AgentsSessionsSendRunStreamParams struct {
	// Files is uploaded as the "files" part (optional).
	Files io.Reader
	FilesName string
	UserMessage *string
	TimeoutSeconds *int64
	IncludeThinking *bool
	IncludeToolActivity *bool
	StreamDeltas *bool
	Pages []string
	Include []IncludeOption
}

// SendRunStream Send a message with file attachments and stream the agent run via SSE (incremental deltas)
//
// Stream the response as incremental deltas (partial chunks). `stream_deltas`
// defaults to true and is overridable; pass false for accumulated chunks.
// 
// With `include=outputs`, just before the final `completion` the stream sends one `citation`
// event per citation (`{"output": {ref}, "citation": {...}}`, in number order) and then one
// `output` event (`{"ref", "signal_id", "turn", "text", "citations": [n...], "scores"}`).
// Every other event, and the `completion`, is unchanged.
//
// Deprecated: Use SendRunStreamWithParams, which sends optional fields only when set.
func (s *AgentsSessionsService) SendRunStream(ctx context.Context, sessionId string, file io.Reader, fileName string, userMessage string, timeoutSeconds int64, includeThinking bool, includeToolActivity bool, streamDeltas bool, files []string) (*EventStream[interface{}], error) {
	var userMessagePtr *string
	if userMessage != "" {
		userMessagePtr = &userMessage
	}
	var timeoutSecondsPtr *int64
	if timeoutSeconds != 0 {
		timeoutSecondsPtr = &timeoutSeconds
	}
	return s.SendRunStreamWithParams(ctx, sessionId, &AgentsSessionsSendRunStreamParams{Files: file, FilesName: fileName, UserMessage: userMessagePtr, TimeoutSeconds: timeoutSecondsPtr, IncludeThinking: &includeThinking, IncludeToolActivity: &includeToolActivity, StreamDeltas: &streamDeltas})
}

// SendRunStreamWithParams Send a message with file attachments and stream the agent run via SSE (incremental deltas)
//
// Stream the response as incremental deltas (partial chunks). `stream_deltas`
// defaults to true and is overridable; pass false for accumulated chunks.
// 
// With `include=outputs`, just before the final `completion` the stream sends one `citation`
// event per citation (`{"output": {ref}, "citation": {...}}`, in number order) and then one
// `output` event (`{"ref", "signal_id", "turn", "text", "citations": [n...], "scores"}`).
// Every other event, and the `completion`, is unchanged.
func (s *AgentsSessionsService) SendRunStreamWithParams(ctx context.Context, sessionId string, params *AgentsSessionsSendRunStreamParams) (*EventStream[interface{}], error) {
	if params == nil {
		params = &AgentsSessionsSendRunStreamParams{}
	}
	files := params.Files
	filesName := params.FilesName
	userMessage := params.UserMessage
	timeoutSeconds := params.TimeoutSeconds
	includeThinking := params.IncludeThinking
	includeToolActivity := params.IncludeToolActivity
	streamDeltas := params.StreamDeltas
	pages := params.Pages
	include := params.Include
	path := "/sessions/" + fmt.Sprintf("%v", sessionId) + "/run/stream"

	formFields := url.Values{}
	if userMessage != nil {
		formFields.Set("user_message", FormValue(*userMessage))
	}
	if timeoutSeconds != nil {
		formFields.Set("timeout_seconds", FormValue(*timeoutSeconds))
	}
	if includeThinking != nil {
		formFields.Set("include_thinking", FormValue(*includeThinking))
	}
	if includeToolActivity != nil {
		formFields.Set("include_tool_activity", FormValue(*includeToolActivity))
	}
	if streamDeltas != nil {
		formFields.Set("stream_deltas", FormValue(*streamDeltas))
	}
	for _, v := range pages {
		formFields.Add("pages", FormValue(v))
	}
	for _, v := range include {
		formFields.Add("include", FormValue(v))
	}

	uploadFields := []UploadField{}
	if files != nil {
		uploadFields = append(uploadFields, UploadField{FieldName: "files", Reader: files, FileName: filesName})
	}

	resp, err := s.client.http.DoUploadFormStream(ctx, RequestOptions{
		Method: "POST",
		Path:   path,
	}, uploadFields, formFields)
	if err != nil {
		return nil, err
	}
	return JSONEventStream[interface{}](resp), nil
}
