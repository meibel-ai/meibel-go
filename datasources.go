package v2

import (
	"context"
	"fmt"
	"net/url"
)

// DatasourcesService handles Datasources operations.
type DatasourcesService struct {
	client *MeibelClient
	DataElements *DataElementsService
	Downloads *DownloadsService
	FileUploads *FileUploadsService
	Ingest *IngestService
	Tables *TablesService
}

// DatasourcesListOptions contains optional parameters for List.
type DatasourcesListOptions struct {
	// Cursor for the next page, from a previous page's `next_cursor`
	PageCursor *string
	// Page through datasources this many at a time. Omit both `page_size` and `page_cursor` to get every datasource in one response
	PageSize *int64
}

// DatasourcesGetOptions contains optional parameters for Get.
type DatasourcesGetOptions struct {
	// Include table and column details (structured datasources only)
	IncludeTables *bool
}

// List List Datasources
//
// Deprecated: Use ListWithOptions, which takes the request's newer arguments.
func (s *DatasourcesService) List(ctx context.Context) (*DatasourceListResponse, error) {
	return s.ListWithOptions(ctx, nil)
}

// ListWithOptions List Datasources
func (s *DatasourcesService) ListWithOptions(ctx context.Context, opts *DatasourcesListOptions) (*DatasourceListResponse, error) {
	path := "/datasources"
	query := url.Values{}
	if opts != nil && opts.PageCursor != nil {
		query.Set("page_cursor", FormValue(*opts.PageCursor))
	}
	if opts != nil && opts.PageSize != nil {
		query.Set("page_size", FormValue(*opts.PageSize))
	}

	var result DatasourceListResponse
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

// DatasourcesCreateOptions contains parameters for Create.
type DatasourcesCreateOptions struct {
	// Human-readable datasource name
	Name string
	// What this datasource contains
	Description *string
	// Connection configuration — omit for file-upload datasources
	Connector *ConnectorConfig
	// Optional metadata extraction config to apply after creation
	MetadataConfig interface{}
	// Parse priority for this datasource's ingests. Defaults to 'standard'
	ParsePriority *ParsePriority
	// How often to re-sync: 'manual', 'hourly', 'daily', 'weekly', 'monthly', or a 5-field cron expression (minute hour day-of-month month day-of-week, e.g. '0 6 * * 1' for Mondays at 06:00). The daily, weekly and monthly keywords run at the time of this request; use cron to pick the time. Defaults to 'manual'
	SyncSchedule *string
}

// Create Create Datasource
func (s *DatasourcesService) Create(ctx context.Context, opts DatasourcesCreateOptions) (*DatasourceResponse, error) {
	path := "/datasources"
	var err error

	metadataConfigResolved, err := resolveMetadata(opts.MetadataConfig)
	if err != nil {
		return nil, err
	}

	metadataConfigTyped, _ := metadataConfigResolved.(*MetadataConfigRequest)
	body := CreateDatasourceRequest{
		Name: opts.Name,
		Description: opts.Description,
		Connector: opts.Connector,
		MetadataConfig: metadataConfigTyped,
		ParsePriority: opts.ParsePriority,
		SyncSchedule: opts.SyncSchedule,
	}

	var result DatasourceResponse
	err = s.client.http.Do(ctx, RequestOptions{
		Method: "POST",
		Path:   path,
		Body:   body,
	}, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// Get Get Datasource
func (s *DatasourcesService) Get(ctx context.Context, datasourceId string, opts *DatasourcesGetOptions) (*DatasourceResponse, error) {
	path := "/datasources/" + fmt.Sprintf("%v", datasourceId)
	query := url.Values{}
	if opts != nil && opts.IncludeTables != nil {
		query.Set("include_tables", FormValue(*opts.IncludeTables))
	}

	var result DatasourceResponse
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

// Update Update Datasource
func (s *DatasourcesService) Update(ctx context.Context, datasourceId string, body UpdateDatasourceRequest) (*DatasourceResponse, error) {
	path := "/datasources/" + fmt.Sprintf("%v", datasourceId)

	var result DatasourceResponse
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

// Delete Delete Datasource
func (s *DatasourcesService) Delete(ctx context.Context, datasourceId string) (*DeleteDatasourceResponse, error) {
	path := "/datasources/" + fmt.Sprintf("%v", datasourceId)

	var result DeleteDatasourceResponse
	err := s.client.http.Do(ctx, RequestOptions{
		Method: "DELETE",
		Path:   path,
	}, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}
