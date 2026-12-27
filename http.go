package v2

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"time"
)

// HTTPClient handles all HTTP communication with the API.
type HTTPClient struct {
	baseURL    string
	httpClient *http.Client
	headers    map[string]string
}

// HTTPClientConfig holds configuration for the HTTP client.
type HTTPClientConfig struct {
	BaseURL    string
	Timeout    time.Duration
	Headers    map[string]string
	HTTPClient *http.Client
}

// NewHTTPClient creates a new HTTP client with the given configuration.
func NewHTTPClient(config HTTPClientConfig) *HTTPClient {
	client := config.HTTPClient
	if client == nil {
		client = &http.Client{
			Timeout: config.Timeout,
		}
	}

	headers := make(map[string]string)
	headers["Content-Type"] = "application/json"
	headers["Accept"] = "application/json"
	headers["User-Agent"] = "meibel-go/2.2.0"
	for k, v := range config.Headers {
		headers[k] = v
	}

	return &HTTPClient{
		baseURL:    config.BaseURL,
		httpClient: client,
		headers:    headers,
	}
}

// RequestOptions holds options for a single request.
type RequestOptions struct {
	Method     string
	Path       string
	Query      url.Values
	Headers    map[string]string
	Body       interface{}
	FormFields map[string]string // Form fields to send as application/x-www-form-urlencoded (mutually exclusive with Body)
	Stream     bool
}

// Do performs an HTTP request and decodes the response into result.
func (c *HTTPClient) Do(ctx context.Context, opts RequestOptions, result interface{}) error {
	req, err := c.newRequest(ctx, opts)
	if err != nil {
		return err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return &NetworkError{Err: err}
	}
	defer resp.Body.Close()

	if err := c.checkResponse(resp); err != nil {
		return err
	}

	return decodeResponse(resp, result)
}

// decodeResponse reads a successful response into result.
//
// Some endpoints negotiate their representation — /documents/{id}/result serves
// text/plain markdown by default and application/json for ?format=json — so a
// string target receives the body verbatim instead of being decoded. That keeps a
// single generated signature correct for every format.
func decodeResponse(resp *http.Response, result interface{}) error {
	if result == nil || resp.StatusCode == http.StatusNoContent {
		return nil
	}

	if s, ok := result.(*string); ok {
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return &NetworkError{Err: err}
		}
		*s = string(body)
		return nil
	}

	// Decoding a non-JSON body into a struct otherwise fails with an opaque syntax
	// error naming the first byte of the payload; say what actually happened.
	if ct := resp.Header.Get("Content-Type"); ct != "" && !isJSONContentType(ct) {
		return fmt.Errorf("unexpected response content type %q (expected JSON)", ct)
	}

	return json.NewDecoder(resp.Body).Decode(result)
}

// isJSONContentType reports whether a Content-Type denotes JSON, tolerating
// parameters and the +json structured suffix.
func isJSONContentType(ct string) bool {
	if i := strings.IndexByte(ct, ';'); i >= 0 {
		ct = ct[:i]
	}
	ct = strings.ToLower(strings.TrimSpace(ct))
	return ct == "application/json" || strings.HasSuffix(ct, "+json")
}

// DoStream performs an HTTP request and returns the response body for streaming.
func (c *HTTPClient) DoStream(ctx context.Context, opts RequestOptions) (*http.Response, error) {
	opts.Stream = true
	req, err := c.newRequest(ctx, opts)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, &NetworkError{Err: err}
	}

	if err := c.checkResponse(resp); err != nil {
		resp.Body.Close()
		return nil, err
	}

	return resp, nil
}

// FormValue renders a value for a multipart form field or query parameter:
// scalars as text (booleans as true/false), times as RFC 3339, structs and maps
// as JSON.
func FormValue(v interface{}) string {
	switch x := v.(type) {
	case string:
		return x
	case time.Time:
		return x.Format(time.RFC3339Nano)
	case *time.Time:
		if x == nil {
			return ""
		}
		return x.Format(time.RFC3339Nano)
	case fmt.Stringer:
		return x.String()
	case bool, int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		return fmt.Sprint(x)
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.String, reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Float32, reflect.Float64:
		// Named scalar types such as string-backed enums
		return fmt.Sprint(rv.Interface())
	}
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprint(v)
	}
	return string(b)
}

// convertJSON copies a response into an older published type with the same
// JSON fields (used by methods that keep a published result type).
func convertJSON(in interface{}, out interface{}) error {
	b, err := json.Marshal(in)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, out)
}

func valuesFromMap(m map[string]string) url.Values {
	v := url.Values{}
	for k, s := range m {
		v.Set(k, s)
	}
	return v
}

// NumberAsFloat64 reads a JSON number held in an interface{} field (fields the
// API types as "number or integer"). ok is false when the value is absent or
// not a number.
func NumberAsFloat64(v interface{}) (f float64, ok bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case float32:
		return float64(x), true
	case int:
		return float64(x), true
	case int64:
		return float64(x), true
	case int32:
		return float64(x), true
	case json.Number:
		n, err := x.Float64()
		return n, err == nil
	case *float64:
		if x != nil {
			return *x, true
		}
	}
	return 0, false
}

// writeMultipart writes form fields (repeating a key once per value) and then
// any file parts. Files with a nil Reader are skipped.
func writeMultipart(writer *multipart.Writer, files []UploadField, formFields url.Values) error {
	for k, vs := range formFields {
		for _, v := range vs {
			if err := writer.WriteField(k, v); err != nil {
				return err
			}
		}
	}
	for _, f := range files {
		if f.Reader == nil {
			continue
		}
		part, err := writer.CreateFormFile(f.FieldName, f.FileName)
		if err != nil {
			return err
		}
		if _, err := io.Copy(part, f.Reader); err != nil {
			return err
		}
	}
	return nil
}

// UploadField represents a file field in a multipart upload.
type UploadField struct {
	FieldName string
	Reader    io.Reader
	FileName  string
}

// DoUpload performs a multipart file upload and decodes the JSON response.
// Uses io.Pipe for zero-copy streaming (no buffering the entire file in memory).
func (c *HTTPClient) DoUpload(ctx context.Context, opts RequestOptions, files []UploadField, formFields map[string]string, result interface{}) error {
	return c.DoUploadForm(ctx, opts, files, valuesFromMap(formFields), result)
}

// DoUploadForm is DoUpload with multi-valued form fields: each value of a key
// is sent as its own part, which is how list fields are encoded.
func (c *HTTPClient) DoUploadForm(ctx context.Context, opts RequestOptions, files []UploadField, formFields url.Values, result interface{}) error {
	pr, pw := io.Pipe()
	writer := multipart.NewWriter(pw)

	go func() {
		defer pw.Close()
		defer writer.Close()
		if err := writeMultipart(writer, files, formFields); err != nil {
			pw.CloseWithError(err)
			return
		}
	}()

	u, err := url.Parse(c.baseURL + opts.Path)
	if err != nil {
		return err
	}
	if opts.Query != nil {
		u.RawQuery = opts.Query.Encode()
	}

	method := opts.Method
	if method == "" {
		method = http.MethodPost
	}

	req, err := http.NewRequestWithContext(ctx, method, u.String(), pr)
	if err != nil {
		return err
	}

	// Set headers — Content-Type must be multipart, not application/json
	for k, v := range c.headers {
		if k != "Content-Type" {
			req.Header.Set(k, v)
		}
	}
	for k, v := range opts.Headers {
		req.Header.Set(k, v)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return &NetworkError{Err: err}
	}
	defer resp.Body.Close()

	if err := c.checkResponse(resp); err != nil {
		return err
	}

	return decodeResponse(resp, result)
}

// DoUploadStream performs a multipart file upload and returns the raw streaming
// response for SSE consumption. Like DoUpload it streams the body via io.Pipe
// (no buffering); like DoStream it sets Accept: text/event-stream and leaves the
// response body open for the caller (EventStream) to consume and close.
func (c *HTTPClient) DoUploadStream(ctx context.Context, opts RequestOptions, files []UploadField, formFields map[string]string) (*http.Response, error) {
	return c.DoUploadFormStream(ctx, opts, files, valuesFromMap(formFields))
}

// DoUploadFormStream is DoUploadStream with multi-valued form fields.
func (c *HTTPClient) DoUploadFormStream(ctx context.Context, opts RequestOptions, files []UploadField, formFields url.Values) (*http.Response, error) {
	pr, pw := io.Pipe()
	writer := multipart.NewWriter(pw)

	go func() {
		defer pw.Close()
		defer writer.Close()
		if err := writeMultipart(writer, files, formFields); err != nil {
			pw.CloseWithError(err)
			return
		}
	}()

	u, err := url.Parse(c.baseURL + opts.Path)
	if err != nil {
		return nil, err
	}
	if opts.Query != nil {
		u.RawQuery = opts.Query.Encode()
	}

	method := opts.Method
	if method == "" {
		method = http.MethodPost
	}

	req, err := http.NewRequestWithContext(ctx, method, u.String(), pr)
	if err != nil {
		return nil, err
	}

	for k, v := range c.headers {
		if k != "Content-Type" {
			req.Header.Set(k, v)
		}
	}
	for k, v := range opts.Headers {
		req.Header.Set(k, v)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Accept", "text/event-stream")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, &NetworkError{Err: err}
	}

	if err := c.checkResponse(resp); err != nil {
		resp.Body.Close()
		return nil, err
	}

	return resp, nil
}

func (c *HTTPClient) newRequest(ctx context.Context, opts RequestOptions) (*http.Request, error) {
	u, err := url.Parse(c.baseURL + opts.Path)
	if err != nil {
		return nil, err
	}

	if opts.Query != nil {
		u.RawQuery = opts.Query.Encode()
	}

	var body io.Reader
	isFormEncoded := false
	if len(opts.FormFields) > 0 {
		// URL-encode form fields
		form := url.Values{}
		for k, v := range opts.FormFields {
			form.Set(k, v)
		}
		body = bytes.NewReader([]byte(form.Encode()))
		isFormEncoded = true
	} else if opts.Body != nil {
		data, err := json.Marshal(opts.Body)
		if err != nil {
			return nil, err
		}
		body = bytes.NewReader(data)
	}

	method := opts.Method
	if method == "" {
		method = http.MethodGet
	}

	req, err := http.NewRequestWithContext(ctx, method, u.String(), body)
	if err != nil {
		return nil, err
	}

	// Set default headers
	for k, v := range c.headers {
		req.Header.Set(k, v)
	}

	// Set request-specific headers
	for k, v := range opts.Headers {
		req.Header.Set(k, v)
	}

	// Override Content-Type for form-encoded requests
	if isFormEncoded {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}

	// Set accept header for streaming
	if opts.Stream {
		req.Header.Set("Accept", "text/event-stream")
	}

	return req, nil
}

func (c *HTTPClient) checkResponse(resp *http.Response) error {
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}

	body, _ := io.ReadAll(resp.Body)

	var errBody map[string]interface{}
	if err := json.Unmarshal(body, &errBody); err != nil {
		errBody = map[string]interface{}{"message": string(body)}
	}

	message := errorMessage(errBody)
	if message == "" {
		message = fmt.Sprintf("request failed with status %d", resp.StatusCode)
	}

	var code string
	if c, ok := errBody["code"].(string); ok {
		code = c
	}

	switch resp.StatusCode {
	case http.StatusUnauthorized:
		return &AuthenticationError{APIError: APIError{Status: resp.StatusCode, Message: message, Code: code, Body: errBody}}
	case http.StatusForbidden:
		return &AuthorizationError{APIError: APIError{Status: resp.StatusCode, Message: message, Code: code, Body: errBody}}
	case http.StatusNotFound:
		return &NotFoundError{APIError: APIError{Status: resp.StatusCode, Message: message, Code: code, Body: errBody}}
	case http.StatusUnprocessableEntity:
		return &ValidationError{APIError: APIError{Status: resp.StatusCode, Message: message, Code: code, Body: errBody}}
	case http.StatusTooManyRequests:
		retryAfter := 0
		if ra := resp.Header.Get("Retry-After"); ra != "" {
			fmt.Sscanf(ra, "%d", &retryAfter)
		}
		return &RateLimitError{
			APIError:   APIError{Status: resp.StatusCode, Message: message, Code: code, Body: errBody},
			RetryAfter: retryAfter,
		}
	default:
		if resp.StatusCode >= 500 {
			return &ServerError{APIError: APIError{Status: resp.StatusCode, Message: message, Code: code, Body: errBody}}
		}
		return &APIError{Status: resp.StatusCode, Message: message, Code: code, Body: errBody}
	}
}

// errorMessage reads the message from an error body: "message", "error", or FastAPI's "detail",
// which is a string or a list of validation errors.
func errorMessage(body map[string]interface{}) string {
	if msg, ok := body["message"].(string); ok {
		return msg
	}
	if msg, ok := body["error"].(string); ok {
		return msg
	}
	switch detail := body["detail"].(type) {
	case string:
		return detail
	case []interface{}:
		parts := make([]string, 0, len(detail))
		for _, item := range detail {
			m, ok := item.(map[string]interface{})
			if !ok {
				parts = append(parts, fmt.Sprint(item))
				continue
			}
			msg, _ := m["msg"].(string)
			var loc []string
			if l, ok := m["loc"].([]interface{}); ok {
				for _, x := range l {
					loc = append(loc, fmt.Sprint(x))
				}
			}
			if len(loc) > 0 {
				parts = append(parts, strings.Join(loc, ".")+": "+msg)
			} else {
				parts = append(parts, msg)
			}
		}
		return strings.Join(parts, "; ")
	case nil:
		return ""
	default:
		return fmt.Sprint(detail)
	}
}
