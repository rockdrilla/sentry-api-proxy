package main

import (
	"io"
	"log"
	"net/http"
	"slices"
	"time"

	_httputil "github.com/rockdrilla/sentry-api-proxy/internal/httputil"
)

const (
	httpServerReadTimeout       = 25 * time.Second
	httpServerReadHeaderTimeout = 10 * time.Second
	httpServerWriteTimeout      = 25 * time.Second
)

var (
	httpMethods = []string{
		"GET",
		"HEAD",
		"OPTIONS",
		"CONNECT",
		"DELETE",
		"PATCH",
		"POST",
		"PUT",
		"TRACE",
	}

	httpBlockedUris = []string{
		"/_static/",
	}
)

func initHttpServer() *http.Server {
	mux := http.NewServeMux()
	for _, u := range httpBlockedUris {
		mux.HandleFunc(u, httpBadRequest)
	}
	for _, m := range httpMethods {
		mux.HandleFunc(m+" /", httpHandleMethod)
	}
	// last resort
	mux.HandleFunc("/", httpBadRequest)

	srv := &http.Server{
		Addr:    cfg.Listen,
		Handler: mux,

		DisableGeneralOptionsHandler: true,

		ReadTimeout:       httpServerReadTimeout,
		ReadHeaderTimeout: httpServerReadHeaderTimeout,
		WriteTimeout:      httpServerWriteTimeout,
	}
	srv.SetKeepAlivesEnabled(false)

	return srv
}

func httpDefaultHeaders(w http.ResponseWriter) {
	h := w.Header()
	h.Set("Server", httpAgent)
}

func httpBadRequest(w http.ResponseWriter, req *http.Request) {
	httpDefaultHeaders(w)
	_httputil.GenericError(w, req, http.StatusBadRequest)
}

func httpRequestIsAliasToken(req *http.Request) bool {
	tokens := _httputil.GetAuthBearer(req)
	return slices.ContainsFunc(tokens, func(t string) bool {
		return slices.Contains(cfg.AliasTokens, t)
	})
}

func httpWarpRequest(req *http.Request) (*http.Request, error) {
	return _httputil.WarpRequest(cfg.SentryUri, req)
}

func httpHandleMethod(w http.ResponseWriter, req *http.Request) {
	bypass := false
	if cfg.UseAliasTokens {
		bypass = !httpRequestIsAliasToken(req)
	}

	c := proxyClient
	if bypass {
		c = bypassClient
	}

	newReq, err := httpWarpRequest(req)
	if err != nil {
		log.Printf("httpWarpRequest() error: %v", err)

		_httputil.GenericError(w, req, http.StatusInternalServerError)
		return
	}

	resp, err := c.Do(newReq)
	if err != nil {
		if resp != nil {
			log.Printf("HttpExecutor.Do() error (upstream code: %v): %v", resp.StatusCode, err)
		} else {
			log.Printf("HttpExecutor.Do() error: %v", err)
		}

		_httputil.GenericError(w, req, http.StatusServiceUnavailable)
		return
	}
	defer resp.Body.Close()

	for hName, hValues := range resp.Header {
		for _, v := range hValues {
			w.Header().Add(hName, v)
		}
	}
	httpDefaultHeaders(w)
	w.WriteHeader(resp.StatusCode)

	_, _ = io.Copy(w, resp.Body)
}
