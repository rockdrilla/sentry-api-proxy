package main

import (
	httpclient "github.com/rockdrilla/sentry-api-proxy/internal/httpclient"
)

var (
	proxyClient  httpclient.HttpExecutor
	bypassClient httpclient.HttpExecutor
)

func initHttpClient() {
	proxyClient = httpclient.NewProxyClient(httpAgent, tokenProvider)
	if cfg.UseAliasTokens {
		bypassClient = httpclient.NewBypassClient(httpAgent)
	}
}
