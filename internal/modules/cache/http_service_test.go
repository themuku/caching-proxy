package cache

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"caching-proxy/internal/interfaces"
)

func TestHttpCacheServiceGetReturnsReusableBody(t *testing.T) {
	service := NewHttpCacheService()
	request := httptest.NewRequest(http.MethodGet, "http://example.test/resource", nil)
	response := http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"X-Test": []string{"cached"}},
		Body:       io.NopCloser(strings.NewReader("cached body")),
	}
	if err := service.Set(interfaces.HttpCache{
		Request: *request, Response: response, TTL: time.Now().Add(time.Minute),
	}); err != nil {
		t.Fatalf("Set() error = %v", err)
	}

	for i := 0; i < 2; i++ {
		got, err := service.Get(request.URL.String())
		if err != nil {
			t.Fatalf("Get() error = %v", err)
		}
		body, err := io.ReadAll(got.Body)
		got.Body.Close()
		if err != nil {
			t.Fatalf("reading response body: %v", err)
		}
		if string(body) != "cached body" {
			t.Fatalf("body = %q, want %q", body, "cached body")
		}
		if got.Header.Get("X-Test") != "cached" {
			t.Fatalf("X-Test = %q, want cached", got.Header.Get("X-Test"))
		}
	}
}

func TestHttpCacheServiceGetRejectsMissingAndExpiredEntries(t *testing.T) {
	service := NewHttpCacheService()
	if _, err := service.Get(" "); err == nil {
		t.Fatal("Get() with blank key succeeded")
	}
	if _, err := service.Get("missing"); err == nil {
		t.Fatal("Get() with missing key succeeded")
	}

	request := httptest.NewRequest(http.MethodGet, "http://example.test/expired", nil)
	if err := service.Set(interfaces.HttpCache{
		Request:  *request,
		Response: http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("old"))},
		TTL:      time.Now().Add(-time.Second),
	}); err != nil {
		t.Fatalf("Set() error = %v", err)
	}
	if _, err := service.Get(request.URL.String()); err == nil {
		t.Fatal("Get() for expired entry succeeded")
	}
}

func TestHttpCacheServiceSetRejectsRequestOver80KiB(t *testing.T) {
	service := NewHttpCacheService()
	request := httptest.NewRequest(http.MethodPost, "http://example.test/resource", strings.NewReader(strings.Repeat("r", MAX_BYTE_SIZE)))
	response := http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("ok"))}

	err := service.Set(interfaces.HttpCache{
		Request: *request, Response: response, TTL: time.Now().Add(time.Minute),
	})
	if err == nil {
		t.Fatal("Set() accepted a request larger than 80 KiB")
	}
	if !strings.Contains(err.Error(), "request size") {
		t.Fatalf("Set() error = %v, want request size error", err)
	}
}

func TestHttpCacheServiceSetRejectsResponseOver80KiB(t *testing.T) {
	service := NewHttpCacheService()
	request := httptest.NewRequest(http.MethodGet, "http://example.test/resource", nil)
	response := http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(strings.Repeat("r", MAX_BYTE_SIZE+1))),
	}

	err := service.Set(interfaces.HttpCache{
		Request: *request, Response: response, TTL: time.Now().Add(time.Minute),
	})
	if err == nil {
		t.Fatal("Set() accepted a response larger than 80 KiB")
	}
	if !strings.Contains(err.Error(), "response size") {
		t.Fatalf("Set() error = %v, want response size error", err)
	}
}

func BenchmarkHttpCacheServiceGet(b *testing.B) {
	service := NewHttpCacheService()
	request := httptest.NewRequest(http.MethodGet, "http://example.test/resource", nil)
	if err := service.Set(interfaces.HttpCache{
		Request: *request,
		Response: http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"text/plain"}},
			Body:       io.NopCloser(strings.NewReader(strings.Repeat("x", 1024))),
		},
		TTL: time.Now().Add(time.Hour),
	}); err != nil {
		b.Fatalf("Set() error = %v", err)
	}

	b.ReportAllocs()
	b.SetBytes(1024)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		response, err := service.Get(request.URL.String())
		if err != nil {
			b.Fatal(err)
		}
		_, _ = io.Copy(io.Discard, response.Body)
		_ = response.Body.Close()
	}
}
