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

// DeploymentsDeleteOptions contains optional parameters for Delete.
type DeploymentsDeleteOptions struct {
	// Why, recorded in the history
	ChangeNote *string
}

// DeploymentsHistoryOptions contains optional parameters for History.
type DeploymentsHistoryOptions struct {
	// Maximum number of items to return
	Limit *int64
	// Number of items to skip
	Offset *int64
}

// List List Agent Deployments
//
// The agent's deployments.
func (s *DeploymentsService) List(ctx context.Context, agentId string) (*AgentDeploymentsResponse, error) {
	path := "/agents/" + fmt.Sprintf("%v", agentId) + "/deployments"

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

// Create Create Agent Deployment
//
// Create a deployment of the agent on one of its versions.
func (s *DeploymentsService) Create(ctx context.Context, agentId string, body CreateAgentDeploymentRequest) (*AgentDeployment, error) {
	path := "/agents/" + fmt.Sprintf("%v", agentId) + "/deployments"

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

// Get Get Agent Deployment
func (s *DeploymentsService) Get(ctx context.Context, agentId string, name string) (*AgentDeployment, error) {
	path := "/agents/" + fmt.Sprintf("%v", agentId) + "/deployments/" + fmt.Sprintf("%v", name)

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

// Update Update Agent Deployment
//
// Repoint, rename, enable, disable or change a deployment. Only the fields sent change.
func (s *DeploymentsService) Update(ctx context.Context, agentId string, name string, body UpdateAgentDeploymentRequest) (*AgentDeployment, error) {
	path := "/agents/" + fmt.Sprintf("%v", agentId) + "/deployments/" + fmt.Sprintf("%v", name)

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

// Delete Delete Agent Deployment
//
// Delete a deployment.
func (s *DeploymentsService) Delete(ctx context.Context, agentId string, name string, opts *DeploymentsDeleteOptions) error {
	path := "/agents/" + fmt.Sprintf("%v", agentId) + "/deployments/" + fmt.Sprintf("%v", name)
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

// History Get Agent Deployment History
//
// Every change to the deployment, newest first.
func (s *DeploymentsService) History(ctx context.Context, agentId string, name string, opts *DeploymentsHistoryOptions) (*AgentDeploymentHistoryResponse, error) {
	path := "/agents/" + fmt.Sprintf("%v", agentId) + "/deployments/" + fmt.Sprintf("%v", name) + "/history"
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
