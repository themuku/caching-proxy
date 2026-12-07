package middlewares

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCacheMiddlewareCachesSuccessfulGET(t *testing.T) {
	calls := 0
	handler := CacheMiddleware(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("X-Origin", "yes")
		fmt.Fprintf(w, "response %d", calls)
	})

	for i := 0; i < 2; i++ {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "http://proxy.test/item", nil))
		if recorder.Code != http.StatusOK || recorder.Body.String() != "response 1" {
			t.Fatalf("request %d got status %d and body %q", i+1, recorder.Code, recorder.Body.String())
		}
		if recorder.Header().Get("X-Origin") != "yes" {
			t.Fatalf("request %d missing cached response header", i+1)
		}
	}
	if calls != 1 {
		t.Fatalf("origin calls = %d, want 1", calls)
	}
}

func TestCacheMiddlewareDoesNotCacheNonGET(t *testing.T) {
	calls := 0
	handler := CacheMiddleware(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.WriteHeader(http.StatusCreated)
	})

	for i := 0; i < 2; i++ {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "http://proxy.test/item", nil))
		if recorder.Code != http.StatusCreated {
			t.Fatalf("status = %d, want %d", recorder.Code, http.StatusCreated)
		}
	}
	if calls != 2 {
		t.Fatalf("handler calls = %d, want 2", calls)
	}
}
