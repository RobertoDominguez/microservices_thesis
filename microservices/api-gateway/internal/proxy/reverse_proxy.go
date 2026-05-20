package proxy

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
)

type ReverseProxy struct {
	target *url.URL
	proxy  *httputil.ReverseProxy
}

func NewReverseProxy(targetURL string) *ReverseProxy {
	parsedURL, err := url.Parse(targetURL)
	if err != nil {
		log.Fatalf("invalid target url %s: %v", targetURL, err)
	}

	reverseProxy := httputil.NewSingleHostReverseProxy(parsedURL)

	originalDirector := reverseProxy.Director
	reverseProxy.Director = func(req *http.Request) {
		originalDirector(req)

		req.Host = parsedURL.Host
		req.URL.Scheme = parsedURL.Scheme
		req.URL.Host = parsedURL.Host

		req.Header.Set("X-Forwarded-Host", req.Host)
		req.Header.Set("X-Gateway", "api-gateway")
	}

	reverseProxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		log.Printf("proxy error to %s: %v", parsedURL.String(), err)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte(`{"message":"service unavailable"}`))
	}

	return &ReverseProxy{
		target: parsedURL,
		proxy:  reverseProxy,
	}
}

func (rp *ReverseProxy) Handler(stripPrefix string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if stripPrefix != "" {
			c.Request.URL.Path = strings.TrimPrefix(c.Request.URL.Path, stripPrefix)
			if c.Request.URL.Path == "" {
				c.Request.URL.Path = "/"
			}
		}

		rp.proxy.ServeHTTP(c.Writer, c.Request)
	}
}