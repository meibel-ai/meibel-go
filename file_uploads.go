package v2

import (
	"context"
	"fmt"
	"io"
	"net/url"
)

// FileUploadsService handles FileUploads operations.
type FileUploadsService struct {
	client *MeibelClient
}

// FileUploadsListContentOptions contains optional parameters for ListContent.
type FileUploadsListContentOptions struct {
	// Folder to list, such as `reports/2026`. Omit for the top level
	Prefix *string
	// The previous page's `continuation_token`, to get the next page
	ContinuationToken *string
	// Maximum entries (folders and files) per page
	Limit *int64
}

// FileUploadsUploadAndListContentOptions contains optional parameters for UploadAndListContent.
type FileUploadsUploadAndListContentOptions struct {
	// Start ingestion after upload completes. Returns ingest_url to poll for status.
	TriggerIngest *bool
	// With trigger_ingest: parse priority for this ingest only, overriding the datasource's own
	ParsePriority *ParsePriority
}

// FileUploadsListUploadsOptions contains optional parameters for ListUploads.
type FileUploadsListUploadsOptions struct {
	// Maximum uploads to return, newest first
	Limit *int64
}

// ListContent List Content
//
// Lists the files uploaded to this datasource, one folder level at a time: folders first, then files, each by name. Page through a large folder with `limit` and `continuation_token`. This lists only what was uploaded to Meibel. A datasource that syncs from an integration or bucket returns nothing here even though it has files; list those with `GET /datasources/{datasource_id}/data-elements`.
func (s *FileUploadsService) ListContent(ctx context.Context, datasourceId string, opts *FileUploadsListContentOptions) *PageIterator[ContentItem] {
	path := "/datasources/" + fmt.Sprintf("%v", datasourceId) + "/content"
	query := url.Values{}
	if opts != nil && opts.Prefix != nil {
		query.Set("prefix", FormValue(*opts.Prefix))
	}
	if opts != nil && opts.ContinuationToken != nil {
		query.Set("continuation_token", FormValue(*opts.ContinuationToken))
	}
	if opts != nil && opts.Limit != nil {
		query.Set("limit", FormValue(*opts.Limit))
	}

	return NewPageIterator(func(ctx context.Context, cursor string) (*Page[ContentItem], error) {
		if cursor != "" {
			query.Set("continuation_token", cursor)
		}

		var resp struct {
			Items []ContentItem `json:"items"`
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

		return &Page[ContentItem]{
			Items:      resp.Items,
			NextCursor: resp.NextCursor,
		}, nil
	})
}

// UploadContent Upload Content (async)
//
// Uploads files to a file-upload datasource and returns right away; follow `sse_url` for progress. Only file-upload datasources accept uploads. A datasource that syncs from an integration or crawls a website returns 409, and nothing is written.
func (s *FileUploadsService) UploadContent(ctx context.Context, datasourceId string, files io.Reader, filesName string) (*UploadContentResponse, error) {
	path := "/datasources/" + fmt.Sprintf("%v", datasourceId) + "/content"

	formFields := url.Values{}

	uploadFields := []UploadField{}
	uploadFields = append(uploadFields, UploadField{FieldName: "files", Reader: files, FileName: filesName})

	var result UploadContentResponse
	err := s.client.http.DoUploadForm(ctx, RequestOptions{
		Method: "POST",
		Path:   path,
	}, uploadFields, formFields, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// UploadAndListContent Upload Content (sync)
//
// Uploads files to a file-upload datasource and waits until they are stored. Only file-upload datasources accept uploads. A datasource that syncs from an integration or crawls a website returns 409, and nothing is written.
func (s *FileUploadsService) UploadAndListContent(ctx context.Context, datasourceId string, files io.Reader, filesName string, opts *FileUploadsUploadAndListContentOptions) (*FileUploadSyncResponse, error) {
	path := "/datasources/" + fmt.Sprintf("%v", datasourceId) + "/content/process"
	query := url.Values{}
	if opts != nil && opts.TriggerIngest != nil {
		query.Set("trigger_ingest", FormValue(*opts.TriggerIngest))
	}
	if opts != nil && opts.ParsePriority != nil {
		query.Set("parse_priority", FormValue(*opts.ParsePriority))
	}

	formFields := url.Values{}

	uploadFields := []UploadField{}
	uploadFields = append(uploadFields, UploadField{FieldName: "files", Reader: files, FileName: filesName})

	var result FileUploadSyncResponse
	err := s.client.http.DoUploadForm(ctx, RequestOptions{
		Method: "POST",
		Path:   path,
		Query:  query,
	}, uploadFields, formFields, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// ListUploads List Uploads
func (s *FileUploadsService) ListUploads(ctx context.Context, datasourceId string, opts *FileUploadsListUploadsOptions) (*UploadHistoryResponse, error) {
	path := "/datasources/" + fmt.Sprintf("%v", datasourceId) + "/uploads"
	query := url.Values{}
	if opts != nil && opts.Limit != nil {
		query.Set("limit", FormValue(*opts.Limit))
	}

	var result UploadHistoryResponse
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

// GetUpload Get Upload
func (s *FileUploadsService) GetUpload(ctx context.Context, uploadId string, datasourceId string) (*UploadStatusResponse, error) {
	path := "/datasources/" + fmt.Sprintf("%v", datasourceId) + "/uploads/" + fmt.Sprintf("%v", uploadId)

	var result UploadStatusResponse
	err := s.client.http.Do(ctx, RequestOptions{
		Method: "GET",
		Path:   path,
	}, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// StreamUploadProgress Stream Upload Progress
func (s *FileUploadsService) StreamUploadProgress(ctx context.Context, uploadId string) (*EventStream[interface{}], error) {
	path := "/datasources/uploads/" + fmt.Sprintf("%v", uploadId) + "/progress"

	resp, err := s.client.http.DoStream(ctx, RequestOptions{
		Method: "GET",
		Path:   path,
	})
	if err != nil {
		return nil, err
	}

	return JSONEventStream[interface{}](resp), nil
}
