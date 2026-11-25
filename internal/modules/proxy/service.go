package proxy

import (
	"io"
	"maps"
	"net/http"
	"time"
)

type Proxy struct {
	client http.Client
}

type ProxyHandler interface {
	Handle(w http.ResponseWriter, r *http.Request)
}

func NewProxyService() *Proxy {
	return &Proxy{
		client: http.Client{
			Transport: &http.Transport{
				MaxIdleConns:        100,
				IdleConnTimeout:     90 * time.Second,
				TLSHandshakeTimeout: 10 * time.Second,
			},
		},
	}
}

func (this *Proxy) HandleProxy(w http.ResponseWriter, r *http.Request) {
	req, err := http.NewRequest(r.Method, r.URL.String(), r.Body)
	if err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	maps.Copy(req.Header, r.Header)

	response, err := this.client.Do(req)
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	defer response.Body.Close()

	maps.Copy(w.Header(), response.Header)

	w.WriteHeader(response.StatusCode)
	io.Copy(w, response.Body)
}
