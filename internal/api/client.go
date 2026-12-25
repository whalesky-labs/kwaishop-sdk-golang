// Package api handles request construction and response envelopes.
package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/whalesky-labs/kwaishop-sdk-golang/internal/signature"
	"github.com/whalesky-labs/kwaishop-sdk-golang/types"
)

const gateway = "https://openapi.kwaixiaodian.com"
const form = "application/x-www-form-urlencoded"

var methodName = regexp.MustCompile(`^[a-zA-Z0-9_]+(\.[a-zA-Z0-9_]+)+$`)

type Client struct {
	AppKey                                     string
	appSecret, signSecret, signMethod, baseURL string
	http                                       http.Client
}

type Option func(*Client)

func WithHTTPClient(h *http.Client) Option {
	return func(c *Client) {
		if h != nil {
			c.http = *h
		}
	}
}

func WithTimeout(d time.Duration) Option { return func(c *Client) { c.http.Timeout = d } }

func WithBaseURL(base string) Option {
	return func(c *Client) { c.baseURL = strings.TrimRight(base, "/") }
}

func WithSignMethod(method string) Option { return func(c *Client) { c.signMethod = method } }

func New(key, appSecret, signSecret string, opts ...Option) *Client {
	c := &Client{
		AppKey:     key,
		appSecret:  appSecret,
		signSecret: signSecret,
		signMethod: signature.HMACSHA256,
		baseURL:    gateway,
		http:       http.Client{Timeout: 15 * time.Second},
	}
	for _, opt := range opts {
		opt(c)
	}
	// Redirects can forward the signed URL or OAuth credentials to a different host.
	c.http.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return c
}

type Operation struct {
	Method, Verb string
	FileField    string
	File         *types.File
}

func (c *Client) Call(ctx context.Context, op Operation, token string, params, result any) error {
	if c.AppKey == "" {
		return &ValidationError{"appKey"}
	}
	if c.signSecret == "" {
		return &ValidationError{"signSecret"}
	}
	if token == "" {
		return &ValidationError{"accessToken"}
	}
	if !methodName.MatchString(op.Method) {
		return &ValidationError{"method"}
	}
	if op.Verb != http.MethodGet && op.Verb != http.MethodPost {
		return &ValidationError{"httpMethod"}
	}
	if c.signMethod != signature.HMACSHA256 && c.signMethod != signature.MD5 {
		return &ValidationError{"signMethod"}
	}
	raw, err := json.Marshal(params)
	if err != nil {
		return &ValidationError{"param"}
	}
	if string(raw) == "null" {
		raw = []byte("{}")
	}
	fields := map[string]string{
		"appkey": c.AppKey, "access_token": token, "method": op.Method, "version": "1",
		"timestamp": strconv.FormatInt(time.Now().UnixMilli(), 10), "signMethod": c.signMethod, "param": string(raw),
	}
	sign, err := signature.Sign(fields, c.signSecret)
	if err != nil {
		return err
	}
	values := url.Values{"sign": {sign}}
	for k, v := range fields {
		values.Set(k, v)
	}
	path := "/" + strings.ReplaceAll(op.Method, ".", "/")
	return c.send(ctx, op.Verb, path, values, op.FileField, op.File, result)
}

func (c *Client) Token(ctx context.Context, grant, value string, result any) error {
	if c.AppKey == "" {
		return &ValidationError{"appKey"}
	}
	if c.appSecret == "" {
		return &ValidationError{"appSecret"}
	}
	fields := url.Values{"app_id": {c.AppKey}, "app_secret": {c.appSecret}, "grant_type": {grant}}
	verb, path := http.MethodGet, "/oauth2/access_token"
	if grant == "refresh_token" {
		verb, path = http.MethodPost, "/oauth2/refresh_token"
	}
	if grant != "client_credentials" {
		if value == "" {
			return &ValidationError{grant}
		}
		fields.Set(grant, value)
	}
	return c.send(ctx, verb, path, fields, "", nil, result)
}

func multipartBody(values url.Values, field string, file *types.File) (io.Reader, string, error) {
	if file == nil || len(file.Content) == 0 || strings.ContainsAny(file.Name, "\r\n") {
		return nil, "", &ValidationError{field}
	}
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	for key := range values {
		if err := writer.WriteField(key, values.Get(key)); err != nil {
			return nil, "", err
		}
	}
	name := file.Name
	if name == "" {
		name = field
	}
	part, err := writer.CreateFormFile(field, name)
	if err != nil {
		return nil, "", err
	}
	if _, err = part.Write(file.Content); err != nil {
		return nil, "", err
	}
	if err = writer.Close(); err != nil {
		return nil, "", err
	}
	return &buf, writer.FormDataContentType() + "; charset=utf-8", nil
}

func (c *Client) send(ctx context.Context, verb, path string, fields url.Values, fileField string, file *types.File, result any) error {
	target := c.baseURL + path
	var body io.Reader
	contentType := form
	switch {
	case fileField != "":
		var err error
		body, contentType, err = multipartBody(fields, fileField, file)
		if err != nil {
			return err
		}
	case verb == http.MethodGet:
		target += "?" + fields.Encode()
	default:
		body = strings.NewReader(fields.Encode())
	}
	req, err := http.NewRequestWithContext(ctx, verb, target, body)
	if err != nil {
		return &ValidationError{"request"}
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Accept", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		var u *url.Error
		if errors.As(err, &u) {
			err = u.Err
		}
		return &TransportError{err}
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return &TransportError{err}
	}
	return decode(resp.StatusCode, raw, result)
}

func decode(status int, raw []byte, result any) error {
	var envelope struct {
		types.Response
		Status     *int   `json:"result"`
		Error      string `json:"error"`
		CamelError string `json:"errorMsg"`
		Message    string `json:"message"`
	}
	err := json.Unmarshal(raw, &envelope)
	if err == nil && envelope.Status != nil && *envelope.Status != 1 {
		envelope.Response.Result = *envelope.Status
		if envelope.ErrorMsg == "" {
			for _, msg := range []string{envelope.CamelError, envelope.Msg, envelope.Message, envelope.Error} {
				if msg != "" {
					envelope.ErrorMsg = msg
					break
				}
			}
		}
		return &APIError{Response: envelope.Response, ErrorType: envelope.Error, StatusCode: status, Raw: raw}
	}
	if status < 200 || status >= 300 {
		return &HTTPError{status}
	}
	if err != nil || envelope.Status == nil {
		return &DecodeError{"result"}
	}
	if err = json.Unmarshal(raw, result); err != nil {
		var mismatch *json.UnmarshalTypeError
		if errors.As(err, &mismatch) && mismatch.Field != "" {
			return &DecodeError{mismatch.Field}
		}
		return &DecodeError{"body"}
	}
	return nil
}
