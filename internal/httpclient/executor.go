package httpclient

import (
	"net/http"
)

type HttpExecutor interface {
	Do(req *http.Request) (*http.Response, error)
}
