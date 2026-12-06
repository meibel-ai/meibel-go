package v2

import (
	"context"
	"fmt"
	"net/url"
)

// SessionsService handles Sessions operations.
type SessionsService struct {
	client *MeibelClient
}

// SessionsGetOutputsOptions contains optional parameters for GetOutputs.
type SessionsGetOutputsOptions struct {
	// Turns per page (default 20)
	Limit *int64
	// `next_cursor` from the previous page
	Cursor *string
	// Only the turn of this message: the `signal_id` that `run` returns, or the stream's first event and `connected` data
	SignalId *string
	// Only this turn, by number
	Turn *int64
}

// Get Get Session
func (s *SessionsService) Get(ctx context.Context, sessionId string) (*AgentExecutionDetailsResponse, error) {
	path := "/sessions/" + fmt.Sprintf("%v", sessionId)

	var result AgentExecutionDetailsResponse
	err := s.client.http.Do(ctx, RequestOptions{
		Method: "GET",
		Path:   path,
	}, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// GetMessages Get Session Messages
func (s *SessionsService) GetMessages(ctx context.Context, sessionId string) (*SessionMessagesResponse, error) {
	path := "/sessions/" + fmt.Sprintf("%v", sessionId) + "/messages"

	var result SessionMessagesResponse
	err := s.client.http.Do(ctx, RequestOptions{
		Method: "GET",
		Path:   path,
	}, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// GetOutputs Read a session's cited answers: each turn's answer, its citations and its confidence scores
//
// The session's turns, oldest first. Each turn has its question, its status, its outputs (today the
// answer, with numbered citations to the documents and tables it used) and `scores`: the turn's
// confidence-scoring jobs, which cover every model step of the turn (`covers: "turn"`). Scores arrive a
// few seconds to minutes after the answer; poll until `scores.state` is no longer `pending`.
// 
// To read the answer you just got, pass the `signal_id` from `run` or `run/stream`. Older sessions work
// too: they may have fewer citation fields and no scores.
func (s *SessionsService) GetOutputs(ctx context.Context, sessionId string, opts *SessionsGetOutputsOptions) (*SessionOutputsResponse, error) {
	path := "/sessions/" + fmt.Sprintf("%v", sessionId) + "/outputs"
	query := url.Values{}
	if opts != nil && opts.Limit != nil {
		query.Set("limit", FormValue(*opts.Limit))
	}
	if opts != nil && opts.Cursor != nil {
		query.Set("cursor", FormValue(*opts.Cursor))
	}
	if opts != nil && opts.SignalId != nil {
		query.Set("signal_id", FormValue(*opts.SignalId))
	}
	if opts != nil && opts.Turn != nil {
		query.Set("turn", FormValue(*opts.Turn))
	}

	var result SessionOutputsResponse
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
