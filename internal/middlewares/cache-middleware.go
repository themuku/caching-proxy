package middlewares

import (
	"bytes"
	"caching-proxy/internal/interfaces"
	"caching-proxy/internal/modules/cache"
	"fmt"
	"io"
	"log"
	"maps"
	"net/http"
	"net/http/httptest"
	"time"
)

func CacheMiddleware(next http.HandlerFunc) http.HandlerFunc {
	httpCacheService := cache.NewHttpCacheService()

	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			next(w, r)
			return
		}

		fmt.Printf("Request %v\n", r)

		resp, err := httpCacheService.Get(r.URL.String())
		if err != nil {
			recorder := httptest.NewRecorder()
			next.ServeHTTP(recorder, r)
			resp = *recorder.Result()

			if resp.StatusCode == http.StatusOK {
				cacheData := interfaces.HttpCache{
					Headers:  resp.Header.Clone(),
					Request:  *r,
					Response: resp,
					TTL:      time.Now().Add(10 * time.Second),
				}

				cacheData.Response.Body = io.NopCloser(bytes.NewReader(recorder.Body.Bytes()))

				if err := httpCacheService.Set(cacheData); err != nil {
					log.Printf("cache write failed: %v", err)
				}
			}
		}

		defer resp.Body.Close()
		maps.Copy(w.Header(), resp.Header.Clone())
		w.WriteHeader(resp.StatusCode)
		_, _ = io.Copy(w, resp.Body)
	}
}
