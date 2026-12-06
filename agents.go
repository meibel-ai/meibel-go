package v2

import (
	"context"
	"fmt"
	"net/url"
)

// AgentsService handles Agents operations.
type AgentsService struct {
	client *MeibelClient
	Deployments *DeploymentsService
	Sessions *AgentsSessionsService
	Versions *VersionsService
}

// AgentsListOptions contains optional parameters for List.
type AgentsListOptions struct {
	// Number of items to skip
	Offset *int64
	// Maximum number of items to return
	Limit *int64
	// Field to sort by: created_at, name, display_name
	SortBy *string
	// Sort order: asc or desc
	SortOrder *string
	// If true, return only published agents (latest published version per name)
	PublishedOnly *bool
	// Return only agents whose latest version uses this datasource ID
	DatasourceId *string
	// Return only agents whose latest version produces this artifact (catalog URN)
	ArtifactSchemaId *string
	// Return only agents whose latest version carries this tag (e.g. 'batch-agent', 'batch-definition:<id>')
	Tag *string
}

// AgentsPublishOptions contains optional parameters for Publish.
type AgentsPublishOptions struct {
	// Bypass draft head validation and publish any version directly
	OverrideDraft *bool
}

// AgentsListVersionsOptions contains optional parameters for ListVersions.
type AgentsListVersionsOptions struct {
	// If true, return only published versions. If omitted, return all versions.
	Published *bool
	// Number of items to skip
	Offset *int64
	// Maximum number of items to return
	Limit *int64
}

// List List Agents
func (s *AgentsService) List(ctx context.Context, opts *AgentsListOptions) *PageIterator[AgentSummary] {
	path := "/agents"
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
	if opts != nil && opts.PublishedOnly != nil {
		query.Set("published_only", FormValue(*opts.PublishedOnly))
	}
	if opts != nil && opts.DatasourceId != nil {
		query.Set("datasource_id", FormValue(*opts.DatasourceId))
	}
	if opts != nil && opts.ArtifactSchemaId != nil {
		query.Set("artifact_schema_id", FormValue(*opts.ArtifactSchemaId))
	}
	if opts != nil && opts.Tag != nil {
		query.Set("tag", FormValue(*opts.Tag))
	}

	return NewPageIterator(func(ctx context.Context, cursor string) (*Page[AgentSummary], error) {
		if cursor != "" {
			query.Set("offset", cursor)
		}

		var resp struct {
			Data []AgentSummary `json:"data"`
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

		return &Page[AgentSummary]{
			Items:      resp.Data,
			NextCursor: resp.NextCursor,
		}, nil
	})
}

// Create Create Agent
func (s *AgentsService) Create(ctx context.Context, body CreateAgentDefinitionRequest) (*CreateAgentResponse, error) {
	path := "/agents"

	var result CreateAgentResponse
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

// Get Get Agent
func (s *AgentsService) Get(ctx context.Context, agentId string) (*AgentDetailResponse, error) {
	path := "/agents/" + fmt.Sprintf("%v", agentId)

	var result AgentDetailResponse
	err := s.client.http.Do(ctx, RequestOptions{
		Method: "GET",
		Path:   path,
	}, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// Update Update Agent
//
// **Deprecated.** Use `PUT /agents/id/{agent_id}` instead. See the migration guide: https://docs.meibel.ai/api-reference/guides/migrate-agents-permanent-id
// 
// Save a new version from this version (by version id).
//
// Deprecated: Update is deprecated. Use SaveById instead.
func (s *AgentsService) Update(ctx context.Context, agentId string, body UpdateAgentDefinitionRequest) (*UpdateAgentDefinitionResponse, error) {
	path := "/agents/" + fmt.Sprintf("%v", agentId)

	var result UpdateAgentDefinitionResponse
	err := s.client.http.Do(ctx, RequestOptions{
		Method: "PUT",
		Path:   path,
		Body:   body,
	}, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// Delete Delete Agent
//
// **Deprecated.** Use `DELETE /agents/id/{agent_id}` instead. See the migration guide: https://docs.meibel.ai/api-reference/guides/migrate-agents-permanent-id
// 
// Delete one version (by version id).
//
// Deprecated: Delete is deprecated. Use DeleteById instead.
func (s *AgentsService) Delete(ctx context.Context, agentId string) error {
	path := "/agents/" + fmt.Sprintf("%v", agentId)

	err := s.client.http.Do(ctx, RequestOptions{
		Method: "DELETE",
		Path:   path,
	}, nil)
	if err != nil {
		return err
	}

	return nil
}

// Publish Publish Agent
//
// **Deprecated.** Use `PUT /agents/id/{agent_id}/system-deployment` instead. See the migration guide: https://docs.meibel.ai/api-reference/guides/migrate-agents-permanent-id
// 
// Publish a version (by version id).
//
// Deprecated: Publish is deprecated. Use SetAgentSystem instead.
func (s *AgentsService) Publish(ctx context.Context, agentId string, body PublishAgentDefinitionRequest, opts *AgentsPublishOptions) (*PublishAgentDefinitionResponse, error) {
	path := "/agents/" + fmt.Sprintf("%v", agentId) + "/publish"
	query := url.Values{}
	if opts != nil && opts.OverrideDraft != nil {
		query.Set("override_draft", FormValue(*opts.OverrideDraft))
	}

	var result PublishAgentDefinitionResponse
	err := s.client.http.Do(ctx, RequestOptions{
		Method: "POST",
		Path:   path,
		Query:  query,
		Body:   body,
	}, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// ListVersions List Agent Versions
//
// **Deprecated.** Use `GET /agents/id/{agent_id}/versions` instead. See the migration guide: https://docs.meibel.ai/api-reference/guides/migrate-agents-permanent-id
// 
// The versions of the agent this version belongs to.
//
// Deprecated: ListVersions is deprecated. Use ListAgentById instead.
func (s *AgentsService) ListVersions(ctx context.Context, agentId string, opts *AgentsListVersionsOptions) *PageIterator[AgentVersionSummary] {
	path := "/agents/" + fmt.Sprintf("%v", agentId) + "/versions"
	query := url.Values{}
	if opts != nil && opts.Published != nil {
		query.Set("published", FormValue(*opts.Published))
	}
	if opts != nil && opts.Offset != nil {
		query.Set("offset", FormValue(*opts.Offset))
	}
	if opts != nil && opts.Limit != nil {
		query.Set("limit", FormValue(*opts.Limit))
	}

	return NewPageIterator(func(ctx context.Context, cursor string) (*Page[AgentVersionSummary], error) {
		if cursor != "" {
			query.Set("offset", cursor)
		}

		var resp struct {
			Data []AgentVersionSummary `json:"data"`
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

		return &Page[AgentVersionSummary]{
			Items:      resp.Data,
			NextCursor: resp.NextCursor,
		}, nil
	})
}

// GetById Get Agent By Id
//
// Read an agent by its permanent id, with its current version and its system deployment.
func (s *AgentsService) GetById(ctx context.Context, agentId string) (*AgentByIdResponse, error) {
	path := "/agents/id/" + fmt.Sprintf("%v", agentId)

	var result AgentByIdResponse
	err := s.client.http.Do(ctx, RequestOptions{
		Method: "GET",
		Path:   path,
	}, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// SaveById Save Agent By Id
//
// Save a new version of the agent from its current version. The new version becomes current and
// Latest; no deployment moves. To build on an older version, restore it first.
func (s *AgentsService) SaveById(ctx context.Context, agentId string, body UpdateAgentDefinitionRequest) (*AgentVersion, error) {
	path := "/agents/id/" + fmt.Sprintf("%v", agentId)

	var result AgentVersion
	err := s.client.http.Do(ctx, RequestOptions{
		Method: "PUT",
		Path:   path,
		Body:   body,
	}, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// DeleteById Delete Agent By Id
//
// Delete the agent with all its versions, deployments and shares. Refused (409) while any
// deployment other than the system deployment is enabled: disable those first.
func (s *AgentsService) DeleteById(ctx context.Context, agentId string) error {
	path := "/agents/id/" + fmt.Sprintf("%v", agentId)

	err := s.client.http.Do(ctx, RequestOptions{
		Method: "DELETE",
		Path:   path,
	}, nil)
	if err != nil {
		return err
	}

	return nil
}
