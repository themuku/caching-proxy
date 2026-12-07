package proxy

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestProxyHandleProxyForwardsRequestAndResponse(t *testing.T) {
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/resource" {
			t.Errorf("origin got %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("X-Forwarded-Test") != "forwarded" {
			t.Errorf("origin missing forwarded request header")
		}
		body, _ := io.ReadAll(r.Body)
		if string(body) != "payload" {
			t.Errorf("origin body = %q, want payload", body)
		}
		w.Header().Set("X-Origin", "ok")
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte("origin response"))
	}))
	defer origin.Close()

	request := httptest.NewRequest(http.MethodPost, origin.URL+"/resource", io.NopCloser(strings.NewReader("payload")))
	request.Header.Set("X-Forwarded-Test", "forwarded")
	recorder := httptest.NewRecorder()
	NewProxyService().HandleProxy(recorder, request)

	if recorder.Code != http.StatusAccepted {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusAccepted)
	}
	if recorder.Header().Get("X-Origin") != "ok" {
		t.Fatalf("X-Origin = %q, want ok", recorder.Header().Get("X-Origin"))
	}
	if recorder.Body.String() != "origin response" {
		t.Fatalf("body = %q, want origin response", recorder.Body.String())
	}
}
