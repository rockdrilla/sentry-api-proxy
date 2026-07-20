package main

import (
	"log"
	"net/url"
	"os"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/spf13/pflag"
)

const (
	envListen      = "LISTEN"
	envSentryUri   = "SENTRY_URI"
	envSentryToken = "SENTRY_TOKEN"
	envPgConn      = "PGX_CONN"
	envAliasTokens = "ALIAS_TOKENS"
)

type Config struct {
	Listen      string
	SentryToken string
	AliasTokens []string

	SentryUri *url.URL
	PgConn    *pgx.ConnConfig

	UseSystemToken bool
	UseAliasTokens bool
}

var (
	cfg Config

	fListen      string
	fSentryUri   string
	fSentryToken string
	fPgConn      string
	fAliasTokens []string
)

func init() {
	pflag.StringVar(&fListen, "listen", defaultListenEndpoint(), "listen endpoint (addr:port)")
	pflag.StringVar(&fSentryUri, "sentry-uri", defaultSentryUri(), `Sentry URI`)
	pflag.StringVar(&fSentryToken, "token", defaultTokenValue(), `Sentry API token (either real token or "system")`)
	pflag.StringVar(&fPgConn, "pgx-conn", defaultPgxConnString(), `PostgreSQL connection string (if using "system" token)`)
	pflag.StringSliceVar(&fAliasTokens, "alias-token", defaultAliasTokens(), "token(s) to be replaced with actual Sentry API token")

	pflag.Parse()
}

func flagsToConfig() {
	// NB: "fPgConn" may be empty!
	// refs:
	// - https://pkg.go.dev/github.com/jackc/pgx/v5@v5.9.2/pgconn#ParseConfig
	// - https://www.postgresql.org/docs/current/libpq-connect.html#LIBPQ-CONNSTRING
	// - https://www.postgresql.org/docs/current/libpq-envars.html

	var err error

	if fListen == "" {
		log.Fatal("Listen endpoint is empty")
	}
	cfg.Listen = fListen

	if fSentryUri == "" {
		log.Fatal("Sentry URI is empty")
	}
	cfg.SentryUri, err = url.ParseRequestURI(fSentryUri)
	if err != nil {
		log.Fatalf("invalid Sentry URI format: %v", err)
	}
	if cfg.SentryUri == nil {
		log.Fatal("url.ParseRequestURI() returned nil")
	}

	if fSentryToken == "" {
		log.Fatal("Sentry API token is empty")
	}
	cfg.SentryToken = fSentryToken

	cfg.UseSystemToken = cfg.SentryToken == "system"
	if cfg.UseSystemToken {
		cfg.PgConn, err = pgx.ParseConfig(fPgConn)
		if err != nil {
			log.Fatalf("error while parsing PostgreSQL connection string: %v", err)
		}
		if cfg.PgConn == nil {
			log.Fatal("pgx.ParseConfig() returned nil")
		}
	} else {
		if fPgConn != "" {
			log.Print(`PostgreSQL connection string is meaningless when token is not "system"`)
		}
	}

	if len(fAliasTokens) != 0 {
		slices.Sort(fAliasTokens)
		cfg.AliasTokens = slices.DeleteFunc(slices.Compact(fAliasTokens), func(s string) bool {
			return s == ""
		})
		fAliasTokens = nil // not needed anymore
	}
	cfg.UseAliasTokens = len(cfg.AliasTokens) != 0
}

func defaultListenEndpoint() string {
	rv := os.Getenv(envListen)
	if rv != "" {
		return rv
	}
	return "0.0.0.0:8080"
}

func defaultSentryUri() string {
	rv := os.Getenv(envSentryUri)
	if rv != "" {
		return rv
	}
	return "http://sentry-web:9000"
}

func defaultTokenValue() string {
	rv := os.Getenv(envSentryToken)
	if rv != "" {
		return rv
	}
	return "system"
}

func defaultPgxConnString() string {
	rv := os.Getenv(envPgConn)
	if rv != "" {
		return rv
	}
	return ""
}

func defaultAliasTokens() []string {
	s := os.Getenv(envAliasTokens)
	if s == "" {
		return nil
	}

	rv := strings.Split(s, ";")
	for i := range rv {
		rv[i] = strings.TrimSpace(rv[i])
	}

	return rv
}
