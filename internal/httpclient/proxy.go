package httpclient

import (
	"net/http"
	"runtime"
	"time"

	_token "github.com/rockdrilla/sentry-api-proxy/internal/token"
)

var (
	httpRequestHeadersProxy = []string{
		"Authentication",
		"Authorization",
		"Cookie",
	}

	httpResponseHeadersProxy = []string{
		"Set-Cookie",
		"Www-Authenticate",
	}
)

func blockProxyRequestHeaders(req *http.Request) {
	if req == nil {
		return
	}

	for _, v := range httpRequestHeadersProxy {
		req.Header.Del(v)
	}
}

func blockProxyResponseHeaders(resp *http.Response) {
	if resp == nil {
		return
	}

	for _, v := range httpResponseHeadersProxy {
		resp.Header.Del(v)
	}
}

type ProxyClient struct {
	client  http.Client
	version string
	token   _token.TokenProvider
}

func NewProxyClient(httpAgentVersion string, tokenProvider _token.TokenProvider) HttpExecutor {
	rv := &ProxyClient{
		version: httpAgentVersion,
		token:   tokenProvider,
	}
	return rv
}

func (x *ProxyClient) Do(req *http.Request) (*http.Response, error) {
	blockCommonRequestHeaders(req)
	blockProxyRequestHeaders(req)

	if req.Header.Get("User-Agent") == "" {
		req.Header.Set("User-Agent", x.version)
	}

	var err error
	var tok string
	var resp *http.Response

	for range 2 {
		tok, err = x.token.Get()
		if err != nil {
			return nil, err
		}

		req.Header.Set("Authorization", "Bearer "+tok)

		resp, err = x.client.Do(req)
		if err != nil {
			return nil, err
		}

		if !x.token.IsRenewable() {
			break
		}

		if resp.StatusCode != http.StatusUnauthorized {
			break
		}

		if resp.Body != nil {
			resp.Body.Close()
		}

		_, err = x.token.Renew()
		if err != nil {
			return nil, err
		}

		// take a little breath
		runtime.Gosched()
		time.Sleep(time.Millisecond)
	}

	blockCommonResponseHeaders(resp)
	blockProxyResponseHeaders(resp)

	return resp, nil
}
