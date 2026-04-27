package main

import (
	"log"

	_token "github.com/rockdrilla/sentry-api-proxy/internal/token"
)

var (
	tokenProvider _token.TokenProvider
)

func initTokenProvider() {
	var t _token.TokenProvider
	if cfg.UseSystemToken {
		t = _token.NewSystemToken(cfg.PgConn)
	} else {
		t = _token.NewStaticToken(cfg.SentryToken)
	}
	if t == nil {
		log.Fatal("Token interface is nil")
	}

	_, err := t.Renew()
	if err != nil {
		log.Fatalf("Token init error: %v", err)
	}

	t.BackgroundRenew()
	tokenProvider = t
}
