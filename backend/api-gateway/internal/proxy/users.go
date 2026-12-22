package proxy

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"time"

	"github.com/gostream-org/gostream/api-gateway/internal/httpapi"
)

func Users(target *url.URL) http.Handler {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	transport.ResponseHeaderTimeout = 5 * time.Second
	return &httputil.ReverseProxy{
		Transport: transport,
		Rewrite: func(p *httputil.ProxyRequest) {
			p.SetURL(target)
			p.Out.URL.Path = "/api/v1/users/me"
			p.Out.URL.RawPath = ""
			p.Out.URL.RawQuery = ""
			// Authentication middleware has replaced any browser credentials.
			p.Out.Header = http.Header{"Authorization": {p.In.Header.Get("Authorization")}, "Accept": {"application/json"}}
		},
		ModifyResponse: func(r *http.Response) error {
			r.Header.Del("Set-Cookie")
			r.Header.Del("Location")
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, _ error) { httpapi.Error(w, http.StatusBadGateway) },
	}
}
