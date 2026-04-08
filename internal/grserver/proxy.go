package grserver

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"go.uber.org/zap"
)

type Proxy struct {
	defaultUpstream *url.URL
}

func NewProxy(defaultUpstream string) (*Proxy, error) {
	u, err := url.Parse(defaultUpstream)
	if err != nil {
		return nil, err
	}
	return &Proxy{defaultUpstream: u}, nil
}

// 예시: /api/* 는 default upstream으로 프록시
func (p *Proxy) Handler() http.Handler {
	proxy := httputil.NewSingleHostReverseProxy(p.defaultUpstream)

	origDirector := proxy.Director
	proxy.Director = func(r *http.Request) {
		origDirector(r)

		// gateway prefix 제거 같은 규칙이 필요하면 여기서 처리
		// ex) /api/foo -> /foo
		if strings.HasPrefix(r.URL.Path, "/api/") {
			r.URL.Path = strings.TrimPrefix(r.URL.Path, "/api")
			if r.URL.Path == "" {
				r.URL.Path = "/"
			}
		}

		// hop-by-hop header 정리 등 보강 가능
		// r.Header.Del("Connection") ...
	}

	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		L(r).Error("upstream error", zap.Error(err))
		http.Error(w, "bad gateway", http.StatusBadGateway)
	}

	return proxy
}