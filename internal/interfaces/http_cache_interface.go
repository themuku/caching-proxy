package interfaces

import (
	"net/http"
	"time"
)

type HttpCache struct {
	Headers  http.Header
	Request  http.Request
	Response http.Response
	TTL      time.Time
}
