package gomoralis

import (
	"io"
	"net/http"
	"net/url"
)

type request struct {
	Method   string
	Endpoint string
	Query    url.Values
	Header   http.Header
	Body     io.Reader
	FullURL  string
}
