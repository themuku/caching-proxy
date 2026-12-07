package cache

import (
	"bytes"
	"caching-proxy/internal/interfaces"
	"fmt"
	"io"
	"net/http"
	"net/http/httputil"
	"strings"
	"time"
)

const MAX_BYTE_SIZE = 80 * 1024

type HttpCacheService struct {
	*CacheService[interfaces.HttpCache]
}

func NewHttpCacheService() *HttpCacheService {
	return &HttpCacheService{
		CacheService: NewCacheService[interfaces.HttpCache](),
	}
}

func (s *HttpCacheService) Set(data interfaces.HttpCache) error {
	key := data.Request.URL.String()

	b, err := httputil.DumpRequest(&data.Request, true)
	if err != nil {
		return fmt.Errorf("Error dumping request size")
	}

	if len(b) > MAX_BYTE_SIZE {
		return fmt.Errorf("request size (%d bytes) exceeds cache limit of %d bytes", len(b), MAX_BYTE_SIZE)
	}

	responseBody, err := io.ReadAll(data.Response.Body)
	if err != nil {
		return fmt.Errorf("read response body: %w", err)
	}
	_ = data.Response.Body.Close()
	data.Response.Body = io.NopCloser(bytes.NewReader(responseBody))
	if len(responseBody) > MAX_BYTE_SIZE {
		return fmt.Errorf("response size (%d bytes) exceeds cache limit of %d bytes", len(responseBody), MAX_BYTE_SIZE)
	}

	s.Mx.Lock()
	defer s.Mx.Unlock()

	s.CachedData[key] = data
	return nil
}

func (s *HttpCacheService) Get(key string) (http.Response, error) {
	if strings.TrimSpace(key) == "" {
		return http.Response{}, fmt.Errorf("key must be a non-empty string")
	}

	s.Mx.Lock()
	defer s.Mx.Unlock()

	data, ok := s.CachedData[key]
	if !ok {
		return http.Response{}, fmt.Errorf("no cache entry for %q", key)
	}

	if !time.Now().Before(data.TTL) {
		delete(s.CachedData, key)
		return http.Response{}, fmt.Errorf("cache entry for %q expired", key)
	}

	body, err := io.ReadAll(data.Response.Body)
	_ = data.Response.Body.Close()
	if err != nil {
		delete(s.CachedData, key)
		return http.Response{}, fmt.Errorf("read cached body: %w", err)
	}

	data.Response.Body = io.NopCloser(bytes.NewReader(body))
	s.CachedData[key] = data

	resp := data.Response
	resp.Body = io.NopCloser(bytes.NewReader(body))
	return resp, nil
}
