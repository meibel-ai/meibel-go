package v2

import (
	"context"
	"fmt"
	"net/url"
)

// DataElementsService handles DataElements operations.
type DataElementsService struct {
	client *MeibelClient
}

// DataElementsListOptions contains optional parameters for List.
type DataElementsListOptions struct {
	// Cursor for pagination
	Cursor *string
	// Maximum items to return
	Limit *int64
	// Only files whose last stage is one of these: `discovery`, `parsing`, `ingestion`. Repeat the parameter for several
	Stage []string
	// Only files whose stage status is one of these: `in_progress`, `complete`, `failed`, `partial`. Repeat the parameter for several
	StageStatus []string
}

// DataElementsSearchOptions contains optional parameters for Search.
type DataElementsSearchOptions struct {
	// Cursor for pagination
	Cursor *string
	// Maximum items to return
	Limit *int64
}

// Get Get Data Element
func (s *DataElementsService) Get(ctx context.Context, dataElementId string, datasourceId string) (*DataElementResponse, error) {
	path := "/datasources/" + fmt.Sprintf("%v", datasourceId) + "/data-elements/" + fmt.Sprintf("%v", dataElementId)

	var result DataElementResponse
	err := s.client.http.Do(ctx, RequestOptions{
		Method: "GET",
		Path:   path,
	}, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// Update Update Data Element
func (s *DataElementsService) Update(ctx context.Context, dataElementId string, datasourceId string, body UpdateDataElementRequest) (*DataElementResponse, error) {
	path := "/datasources/" + fmt.Sprintf("%v", datasourceId) + "/data-elements/" + fmt.Sprintf("%v", dataElementId)

	var result DataElementResponse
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

// Delete Delete Data Element
func (s *DataElementsService) Delete(ctx context.Context, dataElementId string, datasourceId string) error {
	path := "/datasources/" + fmt.Sprintf("%v", datasourceId) + "/data-elements/" + fmt.Sprintf("%v", dataElementId)

	err := s.client.http.Do(ctx, RequestOptions{
		Method: "DELETE",
		Path:   path,
	}, nil)
	if err != nil {
		return err
	}

	return nil
}

// List List Data Elements
func (s *DataElementsService) List(ctx context.Context, datasourceId string, opts *DataElementsListOptions) *PageIterator[DataElementResponse] {
	path := "/datasources/" + fmt.Sprintf("%v", datasourceId) + "/data-elements"
	query := url.Values{}
	if opts != nil && opts.Cursor != nil {
		query.Set("cursor", FormValue(*opts.Cursor))
	}
	if opts != nil && opts.Limit != nil {
		query.Set("limit", FormValue(*opts.Limit))
	}
	if opts != nil && opts.Stage != nil {
		for _, v := range opts.Stage {
			query.Add("stage", FormValue(v))
		}
	}
	if opts != nil && opts.StageStatus != nil {
		for _, v := range opts.StageStatus {
			query.Add("stage_status", FormValue(v))
		}
	}

	return NewPageIterator(func(ctx context.Context, cursor string) (*Page[DataElementResponse], error) {
		if cursor != "" {
			query.Set("cursor", cursor)
		}

		var resp struct {
			Items []DataElementResponse `json:"items"`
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

		return &Page[DataElementResponse]{
			Items:      resp.Items,
			NextCursor: resp.NextCursor,
		}, nil
	})
}

// Search Search Data Elements
func (s *DataElementsService) Search(ctx context.Context, datasourceId string, body DataElementSearchRequest, opts *DataElementsSearchOptions) (*DataElementListResponse, error) {
	path := "/datasources/" + fmt.Sprintf("%v", datasourceId) + "/data-elements/search"
	query := url.Values{}
	if opts != nil && opts.Cursor != nil {
		query.Set("cursor", FormValue(*opts.Cursor))
	}
	if opts != nil && opts.Limit != nil {
		query.Set("limit", FormValue(*opts.Limit))
	}

	var result DataElementListResponse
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
