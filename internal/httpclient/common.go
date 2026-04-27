package httpclient

import (
	"net/http"
)

var (
	httpRequestHeadersCommon = []string{
		"Accept-Encoding",
		"Accept-Language",
		"Connection",
		"Expect",
		"Forwarded",
		"Host",
		"Proxy-Authorization",
		"Te",
		"Upgrade",
		"Via",
		"X-Forwarded-For",
		"X-Forwarded-Host",
		"X-Forwarded-Proto",
	}

	httpResponseHeadersCommon = []string{
		// initially empty
	}
)

func blockCommonRequestHeaders(req *http.Request) {
	if req == nil {
		return
	}

	for _, v := range httpRequestHeadersCommon {
		req.Header.Del(v)
	}
	req.Header.Set("Connection", "close")
}

func blockCommonResponseHeaders(resp *http.Response) {
	if resp == nil {
		return
	}

	for _, v := range httpResponseHeadersCommon {
		resp.Header.Del(v)
	}
}
