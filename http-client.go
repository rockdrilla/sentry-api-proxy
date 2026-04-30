package main

import (
	_httpclient "github.com/rockdrilla/sentry-api-proxy/internal/httpclient"
)

var (
	proxyClient  _httpclient.HttpExecutor
	bypassClient _httpclient.HttpExecutor
)

func initHttpClient() {
	proxyClient = _httpclient.NewProxyClient(httpAgent, tokenProvider)
	if cfg.UseAliasTokens {
		bypassClient = _httpclient.NewBypassClient(httpAgent)
	}
}
