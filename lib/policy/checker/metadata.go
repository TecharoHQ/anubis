package checker

import (
	"context"
	"net"
	"net/http"
	"net/url"
)

type RequestMetadata struct {
	Context    context.Context
	RemoteAddr net.IP
	Method     string
	Path       string
	Query      url.Values
	Header     http.Header
	Proto      string
	Request    *http.Request
}

func MetadataFromRequest(r *http.Request) (*RequestMetadata, error) {
	host := r.Header.Get("X-Real-IP")
	addr := net.ParseIP(host)

	meta := RequestMetadata{
		Context:    r.Context(),
		RemoteAddr: addr,
		Method:     r.Method,
		Path:       r.URL.Path,
		Query:      r.URL.Query(),
		Header:     r.Header,
		Request:    r,
	}

	return &meta, nil
}
