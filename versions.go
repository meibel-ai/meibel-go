package v2

import (
	"context"
	"fmt"
)

// VersionsService handles Versions operations.
type VersionsService struct {
	client *MeibelClient
}

// ListAgentById List Agent Versions By Id
//
// The agent's versions with their numbers, newest first.
func (s *VersionsService) ListAgentById(ctx context.Context, agentId string) (*AgentVersionsResponse, error) {
	path := "/agents/id/" + fmt.Sprintf("%v", agentId) + "/versions"

	var result AgentVersionsResponse
	err := s.client.http.Do(ctx, RequestOptions{
		Method: "GET",
		Path:   path,
	}, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// GetAgentHistory Get Agent Version History
//
// The agent's change history, newest first: saves, restores and publishes, with who and why.
func (s *VersionsService) GetAgentHistory(ctx context.Context, agentId string) (*AgentVersionHistoryResponse, error) {
	path := "/agents/id/" + fmt.Sprintf("%v", agentId) + "/versions/history"

	var result AgentVersionHistoryResponse
	err := s.client.http.Do(ctx, RequestOptions{
		Method: "GET",
		Path:   path,
	}, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// GetAgent Get Agent Version
//
// One version of the agent, with its full configuration.
func (s *VersionsService) GetAgent(ctx context.Context, agentId string, version string) (*AgentVersionDetailResponse, error) {
	path := "/agents/id/" + fmt.Sprintf("%v", agentId) + "/versions/" + fmt.Sprintf("%v", version)

	var result AgentVersionDetailResponse
	err := s.client.http.Do(ctx, RequestOptions{
		Method: "GET",
		Path:   path,
	}, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// RestoreAgent Restore Agent Version
//
// Make a version the agent's current version, so the next save builds on it. It copies nothing
// and moves no deployment.
func (s *VersionsService) RestoreAgent(ctx context.Context, agentId string, version string, body *RestoreAgentVersionRequest) (*AgentVersion, error) {
	path := "/agents/id/" + fmt.Sprintf("%v", agentId) + "/versions/" + fmt.Sprintf("%v", version) + "/restore"

	var result AgentVersion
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
