package v2

import (
	"context"
)

// MeService handles Me operations.
type MeService struct {
	client *MeibelClient
}

// Get Get the caller's organization and project
//
// The organization and project the API key belongs to. Every request made with the key works in that project, so this answers which data sources, agents and batches the other routes see.
func (s *MeService) Get(ctx context.Context) (*MeResponse, error) {
	path := "/me"

	var result MeResponse
	err := s.client.http.Do(ctx, RequestOptions{
		Method: "GET",
		Path:   path,
	}, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}
