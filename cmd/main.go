package main

import (
	"caching-proxy/internal/middlewares"
	"caching-proxy/internal/modules/proxy"
	"log"
	"net/http"
)

func main() {
	proxyService := proxy.NewProxyService()
	cacheMiddleware := middlewares.CacheMiddleware

	http.HandleFunc("/", cacheMiddleware(proxyService.HandleProxy))
	log.Fatal(http.ListenAndServe(":3169", nil))
}

// TODO
//
// Open tcp connection and handle connect request
