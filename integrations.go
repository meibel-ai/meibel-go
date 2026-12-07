package v2

import (
	"context"
	"fmt"
	"net/url"
)

// IntegrationsService handles Integrations operations.
type IntegrationsService struct {
	client *MeibelClient
}

// IntegrationsGetOptions contains optional parameters for Get.
type IntegrationsGetOptions struct {
	// Return only this config instead of all of them
	ConfigId *string
}

// List List Integrations
func (s *IntegrationsService) List(ctx context.Context) (*IntegrationListResponse, error) {
	path := "/integrations"

	var result IntegrationListResponse
	err := s.client.http.Do(ctx, RequestOptions{
		Method: "GET",
		Path:   path,
	}, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// Get Get Integration
func (s *IntegrationsService) Get(ctx context.Context, integrationId string, opts *IntegrationsGetOptions) (*IntegrationResponse, error) {
	path := "/integrations/" + fmt.Sprintf("%v", integrationId)
	query := url.Values{}
	if opts != nil && opts.ConfigId != nil {
		query.Set("config_id", FormValue(*opts.ConfigId))
	}

	var result IntegrationResponse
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
