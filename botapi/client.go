package botapi

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"
)

var ErrConfig = errors.New("gtg: bot api configuration rejected")
var ErrResponse = errors.New("gtg: bot api response rejected")
var ErrLimit = errors.New("gtg: bot api limit exceeded")

type Params map[string]any

type Upload struct {
	Name        string
	ContentType string
	Data        []byte
}

type Result struct {
	Raw json.RawMessage
}

type APIError struct {
	Code        int
	Description string
	RetryAfter  time.Duration
}

func (x *APIError) Error() string {
	if x == nil || x.Description == "" {
		return ErrResponse.Error()
	}
	return ErrResponse.Error() + ": " + x.Description
}

func (x *APIError) Is(target error) bool {
	return target == ErrResponse
}

type Option func(*config) error

type config struct {
	baseURL       *url.URL
	httpClient    *http.Client
	retries       int
	maxRetryAfter time.Duration
	maxResponse   int64
	maxDownload   int64
	maxUpload     int64
}

type Client struct {
	token string
	value config
	mu    sync.Mutex
}

func New(token string, options ...Option) (*Client, error) {
	if token == "" || strings.ContainsAny(token, "/?&# \t\r\n") {
		return nil, ErrConfig
	}
	baseURL, err := url.Parse("https://api.telegram.org")
	if err != nil {
		return nil, ErrConfig
	}
	value := config{baseURL: baseURL, httpClient: http.DefaultClient, retries: 2, maxRetryAfter: 30 * time.Second, maxResponse: 8 << 20, maxDownload: 32 << 20, maxUpload: 32 << 20}
	for _, option := range options {
		if option == nil {
			return nil, ErrConfig
		}
		if err := option(&value); err != nil {
			return nil, err
		}
	}
	if value.baseURL == nil || value.httpClient == nil || value.retries < 0 || value.maxRetryAfter < 0 || value.maxResponse < 1024 || value.maxDownload < 1024 || value.maxUpload < 1024 {
		return nil, ErrConfig
	}
	return &Client{token: token, value: value}, nil
}

func WithBaseURL(raw string) Option {
	return func(value *config) error {
		parsed, err := url.Parse(raw)
		if err != nil || parsed.Scheme == "" || parsed.Host == "" || parsed.RawQuery != "" || parsed.Fragment != "" {
			return ErrConfig
		}
		value.baseURL = parsed
		return nil
	}
}

func WithHTTPClient(client *http.Client) Option {
	return func(value *config) error {
		if client == nil {
			return ErrConfig
		}
		value.httpClient = client
		return nil
	}
}

func WithProxy(raw string) Option {
	return func(value *config) error {
		proxy, err := url.Parse(raw)
		if err != nil || proxy.Scheme == "" || proxy.Host == "" {
			return ErrConfig
		}
		transport, ok := http.DefaultTransport.(*http.Transport)
		if !ok {
			return ErrConfig
		}
		copyTransport := transport.Clone()
		copyTransport.Proxy = http.ProxyURL(proxy)
		value.httpClient = &http.Client{Transport: copyTransport}
		return nil
	}
}

func WithRetry(retries int, maxRetryAfter time.Duration) Option {
	return func(value *config) error {
		if retries < 0 || maxRetryAfter < 0 {
			return ErrConfig
		}
		value.retries = retries
		value.maxRetryAfter = maxRetryAfter
		return nil
	}
}

func WithLimits(response, download, upload int64) Option {
	return func(value *config) error {
		if response < 1024 || download < 1024 || upload < 1024 {
			return ErrConfig
		}
		value.maxResponse = response
		value.maxDownload = download
		value.maxUpload = upload
		return nil
	}
}

func (x *Client) Call(ctx context.Context, method string, params Params) (Result, error) {
	if x == nil || ctx == nil || !validMethod(method) {
		return Result{}, ErrConfig
	}
	requestBody, contentType, err := x.encode(params)
	if err != nil {
		return Result{}, err
	}
	for attempt := 0; ; attempt++ {
		request, err := http.NewRequestWithContext(ctx, http.MethodPost, x.methodURL(method), bytes.NewReader(requestBody))
		if err != nil {
			return Result{}, ErrConfig
		}
		request.Header.Set("Content-Type", contentType)
		response, err := x.value.httpClient.Do(request)
		if err != nil {
			if ctx.Err() != nil {
				return Result{}, ctx.Err()
			}
			return Result{}, ErrResponse
		}
		result, apiError, decodeErr := x.decodeResponse(response)
		response.Body.Close()
		if decodeErr == nil {
			return result, nil
		}
		if apiError == nil || apiError.RetryAfter <= 0 || apiError.RetryAfter > x.value.maxRetryAfter || attempt >= x.value.retries {
			return Result{}, decodeErr
		}
		if err := sleep(ctx, apiError.RetryAfter); err != nil {
			return Result{}, err
		}
	}
}

func (x *Client) Typed() GeneratedClient {
	return GeneratedClient{Client: x}
}

func (x *Client) GetUpdates(ctx context.Context, offset int64, timeout time.Duration, allowedUpdates []string) ([]Object, error) {
	if timeout < 0 || timeout > 60*time.Second || offset < 0 {
		return nil, ErrConfig
	}
	params := Params{}
	if offset != 0 {
		params["offset"] = offset
	}
	if timeout != 0 {
		params["timeout"] = int64(timeout / time.Second)
	}
	if len(allowedUpdates) != 0 {
		params["allowed_updates"] = allowedUpdates
	}
	result, err := x.Call(ctx, "getUpdates", params)
	if err != nil {
		return nil, err
	}
	var raw []json.RawMessage
	if err := json.Unmarshal(result.Raw, &raw); err != nil {
		return nil, ErrResponse
	}
	if len(raw) > 10000 {
		return nil, ErrLimit
	}
	updates := make([]Object, len(raw))
	for index := range raw {
		if err := json.Unmarshal(raw[index], &updates[index]); err != nil {
			return nil, ErrResponse
		}
	}
	return updates, nil
}

func (x *Client) Download(ctx context.Context, filePath string) ([]byte, error) {
	if x == nil || ctx == nil || !safeFilePath(filePath) {
		return nil, ErrConfig
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, x.fileURL(filePath), nil)
	if err != nil {
		return nil, ErrConfig
	}
	response, err := x.value.httpClient.Do(request)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, ErrResponse
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, ErrResponse
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, x.value.maxDownload+1))
	if err != nil {
		return nil, ErrResponse
	}
	if int64(len(body)) > x.value.maxDownload {
		clear(body)
		return nil, ErrLimit
	}
	return body, nil
}

func (x *Client) methodURL(method string) string {
	value := *x.value.baseURL
	value.Path = path.Join(value.Path, "bot"+x.token, method)
	return value.String()
}

func (x *Client) fileURL(filePath string) string {
	value := *x.value.baseURL
	value.Path = path.Join(value.Path, "file", "bot"+x.token, filePath)
	return value.String()
}

func (x *Client) encode(params Params) ([]byte, string, error) {
	if len(params) > 128 {
		return nil, "", ErrLimit
	}
	multipartRequired := false
	for key, value := range params {
		if !validParameter(key) {
			return nil, "", ErrConfig
		}
		if _, ok := value.(Upload); ok {
			multipartRequired = true
		}
	}
	if !multipartRequired {
		body, err := json.Marshal(params)
		if err != nil {
			return nil, "", ErrConfig
		}
		if int64(len(body)) > x.value.maxUpload {
			clear(body)
			return nil, "", ErrLimit
		}
		return body, "application/json", nil
	}
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for key, value := range params {
		if upload, ok := value.(Upload); ok {
			if !validUploadName(upload.Name) || int64(len(upload.Data)) > x.value.maxUpload || strings.ContainsAny(upload.ContentType, "\r\n") {
				return nil, "", ErrLimit
			}
			head := textproto.MIMEHeader{}
			head.Set("Content-Disposition", "form-data; name=\""+key+"\"; filename=\""+upload.Name+"\"")
			if upload.ContentType != "" {
				head.Set("Content-Type", upload.ContentType)
			}
			part, err := writer.CreatePart(head)
			if err != nil {
				return nil, "", ErrResponse
			}
			if _, err := part.Write(upload.Data); err != nil {
				return nil, "", ErrResponse
			}
			continue
		}
		text, err := formValue(value)
		if err != nil {
			return nil, "", ErrConfig
		}
		if err := writer.WriteField(key, text); err != nil {
			return nil, "", ErrResponse
		}
	}
	if err := writer.Close(); err != nil {
		return nil, "", ErrResponse
	}
	if int64(body.Len()) > x.value.maxUpload {
		return nil, "", ErrLimit
	}
	return body.Bytes(), writer.FormDataContentType(), nil
}

func (x *Client) decodeResponse(response *http.Response) (Result, *APIError, error) {
	if response == nil {
		return Result{}, nil, ErrResponse
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, x.value.maxResponse+1))
	if err != nil {
		return Result{}, nil, ErrResponse
	}
	defer clear(body)
	if int64(len(body)) > x.value.maxResponse {
		return Result{}, nil, ErrLimit
	}
	var envelope struct {
		OK          *bool           `json:"ok"`
		Result      json.RawMessage `json:"result"`
		ErrorCode   int             `json:"error_code"`
		Description string          `json:"description"`
		Parameters  struct {
			RetryAfter int64 `json:"retry_after"`
		} `json:"parameters"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil || envelope.OK == nil {
		return Result{}, nil, ErrResponse
	}
	if response.StatusCode < 200 || response.StatusCode > 299 || !*envelope.OK {
		apiError := &APIError{Code: envelope.ErrorCode, Description: envelope.Description}
		if envelope.Parameters.RetryAfter > 0 {
			apiError.RetryAfter = time.Duration(envelope.Parameters.RetryAfter) * time.Second
		}
		return Result{}, apiError, apiError
	}
	if len(envelope.Result) == 0 {
		return Result{}, nil, ErrResponse
	}
	return Result{Raw: append(json.RawMessage(nil), envelope.Result...)}, nil, nil
}

func formValue(value any) (string, error) {
	switch typed := value.(type) {
	case string:
		return typed, nil
	case bool:
		return strconv.FormatBool(typed), nil
	case int:
		return strconv.Itoa(typed), nil
	case int64:
		return strconv.FormatInt(typed, 10), nil
	case float64:
		return strconv.FormatFloat(typed, 'f', -1, 64), nil
	case json.Number:
		return typed.String(), nil
	default:
		data, err := json.Marshal(value)
		if err != nil {
			return "", err
		}
		return string(data), nil
	}
}

func validMethod(value string) bool {
	if value == "" || len(value) > 128 {
		return false
	}
	for _, character := range value {
		if character < 'A' || character > 'Z' {
			if character < 'a' || character > 'z' {
				if character < '0' || character > '9' {
					if character != '_' {
						return false
					}
				}
			}
		}
	}
	return true
}

func validParameter(value string) bool {
	return validMethod(value)
}

func safeFilePath(value string) bool {
	return value != "" && !strings.HasPrefix(value, "/") && path.Clean(value) == value && !strings.HasPrefix(value, "../") && !strings.Contains(value, "\\")
}

func validUploadName(value string) bool {
	return value != "" && path.Base(value) == value && !strings.ContainsAny(value, "\\\"\r\n")
}

func sleep(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func secureEqual(left, right string) bool {
	if len(left) != len(right) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(left), []byte(right)) == 1
}

func (x Result) Object() (Object, error) {
	var result Object
	if err := json.Unmarshal(x.Raw, &result); err != nil {
		return nil, ErrResponse
	}
	return result, nil
}

func (x Result) Bool() (bool, error) {
	var result bool
	if err := json.Unmarshal(x.Raw, &result); err != nil {
		return false, ErrResponse
	}
	return result, nil
}

func (x Result) String() (string, error) {
	var result string
	if err := json.Unmarshal(x.Raw, &result); err != nil {
		return "", ErrResponse
	}
	return result, nil
}

func (x Result) Int64() (int64, error) {
	var result int64
	if err := json.Unmarshal(x.Raw, &result); err != nil {
		return 0, ErrResponse
	}
	return result, nil
}

func (x Result) Decode(value any) error {
	if value == nil || json.Unmarshal(x.Raw, value) != nil {
		return ErrResponse
	}
	return nil
}
