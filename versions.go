package v2

import (
	"context"
	"fmt"
)

// VersionsService handles Versions operations.
type VersionsService struct {
	client *MeibelClient
}

// History Get Agent Version History
//
// The agent's change history, newest first: saves, restores and publishes, with who and why.
func (s *VersionsService) History(ctx context.Context, agentId string) (*AgentVersionHistoryResponse, error) {
	path := "/agents/" + fmt.Sprintf("%v", agentId) + "/versions/history"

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

// Get Get Agent Version
//
// One version of the agent, with its full configuration.
func (s *VersionsService) Get(ctx context.Context, agentId string, version string) (*AgentVersionDetailResponse, error) {
	path := "/agents/" + fmt.Sprintf("%v", agentId) + "/versions/" + fmt.Sprintf("%v", version)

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

// Restore Restore Agent Version
//
// Make a version the agent's current version, so the next save builds on it. It copies nothing
// and moves no deployment.
func (s *VersionsService) Restore(ctx context.Context, agentId string, version string, body *RestoreAgentVersionRequest) (*AgentVersion, error) {
	path := "/agents/" + fmt.Sprintf("%v", agentId) + "/versions/" + fmt.Sprintf("%v", version) + "/restore"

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
