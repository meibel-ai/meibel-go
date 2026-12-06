package v2

import (
	"context"
	"fmt"
	"net/url"
)

// DeploymentsService handles Deployments operations.
type DeploymentsService struct {
	client *MeibelClient
}

// DeploymentsDeleteAgentOptions contains optional parameters for DeleteAgent.
type DeploymentsDeleteAgentOptions struct {
	// Why, recorded in the history
	ChangeNote *string
}

// DeploymentsGetAgentHistoryOptions contains optional parameters for GetAgentHistory.
type DeploymentsGetAgentHistoryOptions struct {
	// Maximum number of items to return
	Limit *int64
	// Number of items to skip
	Offset *int64
}

// ListAgent List Agent Deployments
//
// The agent's deployments, its system deployment first.
func (s *DeploymentsService) ListAgent(ctx context.Context, agentId string) (*AgentDeploymentsResponse, error) {
	path := "/agents/id/" + fmt.Sprintf("%v", agentId) + "/deployments"

	var result AgentDeploymentsResponse
	err := s.client.http.Do(ctx, RequestOptions{
		Method: "GET",
		Path:   path,
	}, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// CreateAgent Create Agent Deployment
//
// Create a deployment of the agent on one of its versions.
func (s *DeploymentsService) CreateAgent(ctx context.Context, agentId string, body CreateAgentDeploymentRequest) (*AgentDeployment, error) {
	path := "/agents/id/" + fmt.Sprintf("%v", agentId) + "/deployments"

	var result AgentDeployment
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

// GetAgent Get Agent Deployment
func (s *DeploymentsService) GetAgent(ctx context.Context, agentId string, name string) (*AgentDeployment, error) {
	path := "/agents/id/" + fmt.Sprintf("%v", agentId) + "/deployments/" + fmt.Sprintf("%v", name)

	var result AgentDeployment
	err := s.client.http.Do(ctx, RequestOptions{
		Method: "GET",
		Path:   path,
	}, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// UpdateAgent Update Agent Deployment
//
// Repoint, rename, enable, disable or change a deployment. Only the fields sent change.
func (s *DeploymentsService) UpdateAgent(ctx context.Context, agentId string, name string, body UpdateAgentDeploymentRequest) (*AgentDeployment, error) {
	path := "/agents/id/" + fmt.Sprintf("%v", agentId) + "/deployments/" + fmt.Sprintf("%v", name)

	var result AgentDeployment
	err := s.client.http.Do(ctx, RequestOptions{
		Method: "PATCH",
		Path:   path,
		Body:   body,
	}, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// DeleteAgent Delete Agent Deployment
//
// Delete a deployment. The system deployment is deleted only with its agent.
func (s *DeploymentsService) DeleteAgent(ctx context.Context, agentId string, name string, opts *DeploymentsDeleteAgentOptions) error {
	path := "/agents/id/" + fmt.Sprintf("%v", agentId) + "/deployments/" + fmt.Sprintf("%v", name)
	query := url.Values{}
	if opts != nil && opts.ChangeNote != nil {
		query.Set("change_note", FormValue(*opts.ChangeNote))
	}

	err := s.client.http.Do(ctx, RequestOptions{
		Method: "DELETE",
		Path:   path,
		Query:  query,
	}, nil)
	if err != nil {
		return err
	}

	return nil
}

// GetAgentHistory Get Agent Deployment History
//
// Every change to the deployment, newest first.
func (s *DeploymentsService) GetAgentHistory(ctx context.Context, agentId string, name string, opts *DeploymentsGetAgentHistoryOptions) (*AgentDeploymentHistoryResponse, error) {
	path := "/agents/id/" + fmt.Sprintf("%v", agentId) + "/deployments/" + fmt.Sprintf("%v", name) + "/history"
	query := url.Values{}
	if opts != nil && opts.Limit != nil {
		query.Set("limit", FormValue(*opts.Limit))
	}
	if opts != nil && opts.Offset != nil {
		query.Set("offset", FormValue(*opts.Offset))
	}

	var result AgentDeploymentHistoryResponse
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

// SetAgentSystem Set Agent System Deployment
//
// Set the version the agent's system deployment runs; the agent's first deploy creates it. It
// also publishes that version, so calls by agent name run the same version.
func (s *DeploymentsService) SetAgentSystem(ctx context.Context, agentId string, body SetSystemDeploymentRequest) (*AgentDeployment, error) {
	path := "/agents/id/" + fmt.Sprintf("%v", agentId) + "/system-deployment"

	var result AgentDeployment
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
