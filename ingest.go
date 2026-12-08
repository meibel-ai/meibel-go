package v2

import (
	"context"
	"fmt"
	"net/url"
)

// IngestService handles Ingest operations.
type IngestService struct {
	client *MeibelClient
}

// IngestTriggerOptions contains optional parameters for Trigger.
type IngestTriggerOptions struct {
	// Parse priority for this ingest only, overriding the datasource's own. Omit to use the datasource's priority
	ParsePriority *ParsePriority
}

// IngestListRunsOptions contains optional parameters for ListRuns.
type IngestListRunsOptions struct {
	// Cursor for pagination
	Cursor *string
	// Maximum runs to return
	Limit *int64
}

// Trigger Trigger Ingest
//
// Deprecated: Use TriggerWithOptions, which takes the request's newer arguments.
func (s *IngestService) Trigger(ctx context.Context, datasourceId string) (*TriggerIngestResponse, error) {
	return s.TriggerWithOptions(ctx, datasourceId, nil)
}

// TriggerWithOptions Trigger Ingest
func (s *IngestService) TriggerWithOptions(ctx context.Context, datasourceId string, opts *IngestTriggerOptions) (*TriggerIngestResponse, error) {
	path := "/datasources/" + fmt.Sprintf("%v", datasourceId) + "/trigger-ingest"
	query := url.Values{}
	if opts != nil && opts.ParsePriority != nil {
		query.Set("parse_priority", FormValue(*opts.ParsePriority))
	}

	var result TriggerIngestResponse
	err := s.client.http.Do(ctx, RequestOptions{
		Method: "POST",
		Path:   path,
		Query:  query,
	}, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// GetStatus Get Ingest Status
func (s *IngestService) GetStatus(ctx context.Context, datasourceId string) (*IngestStatusResponse, error) {
	path := "/datasources/" + fmt.Sprintf("%v", datasourceId) + "/ingest-status"

	var result IngestStatusResponse
	err := s.client.http.Do(ctx, RequestOptions{
		Method: "GET",
		Path:   path,
	}, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// ListRuns List Ingest Runs
func (s *IngestService) ListRuns(ctx context.Context, datasourceId string, opts *IngestListRunsOptions) (*IngestRunListResponse, error) {
	path := "/datasources/" + fmt.Sprintf("%v", datasourceId) + "/ingest-runs"
	query := url.Values{}
	if opts != nil && opts.Cursor != nil {
		query.Set("cursor", FormValue(*opts.Cursor))
	}
	if opts != nil && opts.Limit != nil {
		query.Set("limit", FormValue(*opts.Limit))
	}

	var result IngestRunListResponse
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

// ListRunFiles List Ingest Run Files
func (s *IngestService) ListRunFiles(ctx context.Context, runId string, datasourceId string) (*IngestRunFilesResponse, error) {
	path := "/datasources/" + fmt.Sprintf("%v", datasourceId) + "/ingest-runs/" + fmt.Sprintf("%v", runId) + "/files"

	var result IngestRunFilesResponse
	err := s.client.http.Do(ctx, RequestOptions{
		Method: "GET",
		Path:   path,
	}, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}
