package httpreq

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDoJSONRequestAndResponse(t *testing.T) {
	type request struct {
		Name string `json:"name"`
	}

	type response struct {
		Message string `json:"message"`
		Header  string `json:"header"`
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("X-Test-Header"); got != "hello" {
			t.Fatalf("unexpected header: %s", got)
		}

		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decode request: %v", err)
		}

		if req.Name != "gateway" {
			t.Fatalf("unexpected request body: %+v", req)
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(response{
			Message: "ok",
			Header:  r.Header.Get("X-Test-Header"),
		})
	}))
	defer srv.Close()

	reqBody := request{Name: "gateway"}
	headers := map[string]string{
		"X-Test-Header": "hello",
	}

	got, resp, err := Do[request, response](context.Background(), http.MethodPost, srv.URL, headers, &reqBody)
	if err != nil {
		t.Fatalf("Do returned error: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("unexpected status: %d", resp.StatusCode)
	}

	if got.Message != "ok" || got.Header != "hello" {
		t.Fatalf("unexpected response: %+v", got)
	}
}

func TestDoStringResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("pong"))
	}))
	defer srv.Close()

	got, _, err := Do[struct{}, string](context.Background(), http.MethodGet, srv.URL, nil, nil)
	if err != nil {
		t.Fatalf("Do returned error: %v", err)
	}

	if got != "pong" {
		t.Fatalf("unexpected response: %s", got)
	}
}

func TestDoBytesRequest(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}

		if string(raw) != "plain-body" {
			t.Fatalf("unexpected request body: %s", string(raw))
		}

		_, _ = w.Write([]byte("accepted"))
	}))
	defer srv.Close()

	reqBody := []byte("plain-body")
	got, _, err := Do[[]byte, []byte](context.Background(), http.MethodPost, srv.URL, nil, &reqBody)
	if err != nil {
		t.Fatalf("Do returned error: %v", err)
	}

	if string(got) != "accepted" {
		t.Fatalf("unexpected response: %s", string(got))
	}
}

func TestDoHTTPStatusError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "failed", http.StatusBadGateway)
	}))
	defer srv.Close()

	_, _, err := Do[struct{}, string](context.Background(), http.MethodGet, srv.URL, nil, nil)
	if err == nil {
		t.Fatal("expected error")
	}

	statusErr, ok := err.(*HTTPStatusError)
	if !ok {
		t.Fatalf("unexpected error type: %T", err)
	}

	if statusErr.StatusCode != http.StatusBadGateway {
		t.Fatalf("unexpected status code: %d", statusErr.StatusCode)
	}
}
