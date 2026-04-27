package httpclient

import (
	"net/http"
)

type BypassClient struct {
	client  http.Client
	version string
}

func NewBypassClient(httpAgentVersion string) HttpExecutor {
	rv := &BypassClient{
		version: httpAgentVersion,
	}
	return rv
}

func (x *BypassClient) Do(req *http.Request) (*http.Response, error) {
	blockCommonRequestHeaders(req)

	if req.Header.Get("User-Agent") == "" {
		req.Header.Set("User-Agent", x.version)
	}

	resp, err := x.client.Do(req)
	if err != nil {
		return nil, err
	}

	blockCommonResponseHeaders(resp)

	return resp, nil
}
