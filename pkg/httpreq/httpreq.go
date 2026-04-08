package httpreq

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const defaultTimeout = 30 * time.Second

type HTTPStatusError struct {
	StatusCode int
	Body       string
}

func (e *HTTPStatusError) Error() string {
	return fmt.Sprintf("http request failed: status=%d body=%s", e.StatusCode, e.Body)
}

func Do[TReq any, TResp any](ctx context.Context, method, url string, headers map[string]string, body *TReq) (TResp, *http.Response, error) {
	return DoWithClient[TReq, TResp](ctx, nil, method, url, headers, body)
}

func DoWithClient[TReq any, TResp any](ctx context.Context, client *http.Client, method, url string, headers map[string]string, body *TReq) (TResp, *http.Response, error) {
	var zero TResp

	reqBody, contentType, err := encodeBody(body)
	if err != nil {
		return zero, nil, err
	}

	req, err := http.NewRequestWithContext(ctx, method, url, reqBody)
	if err != nil {
		return zero, nil, err
	}

	applyHeaders(req, headers)
	if contentType != "" && req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", contentType)
	}

	httpClient := ensureClient(client)

	resp, err := httpClient.Do(req)
	if err != nil {
		return zero, nil, err
	}

	respBytes, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		return zero, resp, err
	}

	resp.Body = io.NopCloser(bytes.NewReader(respBytes))

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return zero, resp, &HTTPStatusError{
			StatusCode: resp.StatusCode,
			Body:       string(respBytes),
		}
	}

	data, err := decodeResponse[TResp](respBytes)
	if err != nil {
		return zero, resp, err
	}

	return data, resp, nil
}

func ensureClient(client *http.Client) *http.Client {
	if client != nil {
		return client
	}

	return &http.Client{Timeout: defaultTimeout}
}

func applyHeaders(req *http.Request, headers map[string]string) {
	for key, value := range headers {
		req.Header.Set(key, value)
	}
}

func encodeBody[TReq any](body *TReq) (io.Reader, string, error) {
	if body == nil {
		return nil, "", nil
	}

	switch v := any(*body).(type) {
	case nil:
		return nil, "", nil
	case io.Reader:
		return v, "", nil
	case []byte:
		return bytes.NewReader(v), "", nil
	case string:
		return strings.NewReader(v), "text/plain; charset=utf-8", nil
	default:
		raw, err := json.Marshal(v)
		if err != nil {
			return nil, "", err
		}
		return bytes.NewReader(raw), "application/json", nil
	}
}

func decodeResponse[TResp any](raw []byte) (TResp, error) {
	var zero TResp

	switch any(zero).(type) {
	case []byte:
		return any(raw).(TResp), nil
	case string:
		return any(string(raw)).(TResp), nil
	case struct{}:
		return zero, nil
	}

	if len(raw) == 0 {
		return zero, nil
	}

	var out TResp
	if err := json.Unmarshal(raw, &out); err != nil {
		return zero, err
	}

	return out, nil
}
