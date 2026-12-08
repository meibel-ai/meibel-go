package v2

import (
	"context"
	"fmt"
	"net/url"
)

// ExecutionsService handles Executions operations.
type ExecutionsService struct {
	client *MeibelClient
}

// ExecutionsListOptions contains optional parameters for List.
type ExecutionsListOptions struct {
	// Filter by input datasource ID
	InputDatasourceId *string
	Offset *int64
	Limit *int64
	// Field to sort by: start_time, status
	SortBy *string
	SortOrder *string
}

// ExecutionsListItemsOptions contains optional parameters for ListItems.
type ExecutionsListItemsOptions struct {
	// Return items after this data_element_id (the previous page's next_after)
	After *string
	// Items per page
	Limit *int64
}

// List List Batch Executions
func (s *ExecutionsService) List(ctx context.Context, opts *ExecutionsListOptions) (*GetBatchExecutionsResponse, error) {
	path := "/batch-executions"
	query := url.Values{}
	if opts != nil && opts.InputDatasourceId != nil {
		query.Set("input_datasource_id", FormValue(*opts.InputDatasourceId))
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

	var result GetBatchExecutionsResponse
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

// Create Create Batch Execution
func (s *ExecutionsService) Create(ctx context.Context, body CreateBatchExecutionRequest) (*BatchExecutionResponse, error) {
	path := "/batch-executions"

	var result BatchExecutionResponse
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

// GetById Get Batch Execution By Id
func (s *ExecutionsService) GetById(ctx context.Context, executionId string) (*BatchExecutionResponse, error) {
	path := "/batch-executions/id/" + fmt.Sprintf("%v", executionId)

	var result BatchExecutionResponse
	err := s.client.http.Do(ctx, RequestOptions{
		Method: "GET",
		Path:   path,
	}, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// UpdateById Update Batch Execution By Id
//
// Batch executions are updated by the platform only; this endpoint is no longer part of the API.
//
// Deprecated: UpdateById is deprecated. Batch executions are updated by the platform only; this endpoint is no longer part of the API.
func (s *ExecutionsService) UpdateById(ctx context.Context, executionId string, body UpdateBatchExecutionRequest) (*BatchExecutionResponse, error) {
	return nil, fmt.Errorf("%w: UpdateById: %s", ErrEndpointRemoved, "Batch executions are updated by the platform only; this endpoint is no longer part of the API.")
}

// ListItems List Batch Execution Items
//
// One page of a batch execution's items, running or finished, ordered by data_element_id.
// 
// Each item carries its live state and, once an attempt has settled, `result`: its full result (outputs,
// error, warnings, issues, attempts, timestamps). This is where a batch's per-item results are read;
// `GET /batch-executions/id/{execution_id}` no longer returns them for batches run since DEL-1890
// (`items_paged: true`). Follow `next_after` until it is null.
func (s *ExecutionsService) ListItems(ctx context.Context, executionId string, opts *ExecutionsListItemsOptions) (*BatchExecutionItemsPage, error) {
	path := "/batch-executions/id/" + fmt.Sprintf("%v", executionId) + "/items"
	query := url.Values{}
	if opts != nil && opts.After != nil {
		query.Set("after", FormValue(*opts.After))
	}
	if opts != nil && opts.Limit != nil {
		query.Set("limit", FormValue(*opts.Limit))
	}

	var result BatchExecutionItemsPage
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

// GetRealtimeProgress Get Batch Realtime Progress
func (s *ExecutionsService) GetRealtimeProgress(ctx context.Context, executionId string) (*string, error) {
	path := "/batch-executions/id/" + fmt.Sprintf("%v", executionId) + "/realtime-progress"

	var result string
	err := s.client.http.Do(ctx, RequestOptions{
		Method: "GET",
		Path:   path,
	}, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// RetryFailedItems Retry Failed Items
func (s *ExecutionsService) RetryFailedItems(ctx context.Context, executionId string) (*BatchExecutionResponse, error) {
	path := "/batch-executions/id/" + fmt.Sprintf("%v", executionId) + "/retry-failed"

	var result BatchExecutionResponse
	err := s.client.http.Do(ctx, RequestOptions{
		Method: "POST",
		Path:   path,
	}, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// Cancel Cancel Batch Execution
func (s *ExecutionsService) Cancel(ctx context.Context, executionId string) (*BatchExecutionResponse, error) {
	path := "/batch-executions/id/" + fmt.Sprintf("%v", executionId) + "/cancel"

	var result BatchExecutionResponse
	err := s.client.http.Do(ctx, RequestOptions{
		Method: "POST",
		Path:   path,
	}, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}
