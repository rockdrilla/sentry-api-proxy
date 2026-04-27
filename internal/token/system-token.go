package token

import (
	"context"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	systemTokenLifeTime  = 30 * time.Minute
	systemTokenRetryTime = 30 * time.Second

	systemTokenQueryTimeout = 15 * time.Second
	systemTokenSqlQuery     = `SELECT value::TEXT FROM sentry_option WHERE key = 'sentry:system-token' LIMIT 1`
)

type SystemToken struct {
	lock sync.RWMutex
	ts   time.Time
	tok  string
	conn *pgx.ConnConfig

	renewing bool
}

func NewSystemToken(conn *pgx.ConnConfig) TokenProvider {
	if conn == nil {
		log.Fatal("NewSystemToken(): conn is nil")
	}
	return &SystemToken{
		conn: conn,
		tok:  `"NONE"`,
	}
}

func (x *SystemToken) IsStaticToken() bool {
	return false
}

func (x *SystemToken) IsSystemToken() bool {
	return true
}

func (x *SystemToken) IsRenewable() bool {
	return true
}

func (x *SystemToken) IsBackgroundRenewActive() bool {
	x.lock.RLock()
	rv := x.renewing
	x.lock.RUnlock()
	return rv
}

func (x *SystemToken) Get() (string, error) {
	x.lock.RLock()
	rv := x.tok
	x.lock.RUnlock()
	return rv, nil
}

func (x *SystemToken) Renew() (changed bool, err error) {
	changed = false

	var newtok string

	x.lock.Lock()
	newtok, err = x.queryDirect()
	if err == nil {
		changed = x.tok != newtok
		x.ts = time.Now()
		x.tok = newtok
	}
	x.lock.Unlock()

	return changed, err
}

func (x *SystemToken) BackgroundRenew() {
	x.lock.Lock()
	if !x.renewing {
		go x.renewRoutine()
		x.renewing = true
	}
	x.lock.Unlock()
}

func (x *SystemToken) queryDirect() (string, error) {
	ctx, ctx_cancel := context.WithTimeout(context.Background(), systemTokenQueryTimeout)
	defer ctx_cancel()

	return x.queryDirectWithContext(ctx)
}

func (x *SystemToken) queryDirectWithContext(ctx context.Context) (string, error) {
	conn, err := pgx.ConnectConfig(ctx, x.conn)
	if err != nil {
		log.Printf("Unable to connect to database: %v", err)
		return "", err
	}
	defer conn.Close(ctx)

	var rv string

	err = conn.QueryRow(ctx, systemTokenSqlQuery).Scan(&rv)
	if err != nil {
		log.Printf("QueryRow failed: %v", err)
		return "", err
	}

	rv, err = adjustSystemToken(rv)
	if err != nil {
		return "", err
	}
	return rv, nil
}

func adjustSystemToken(tok string) (string, error) {
	// original value is stored being surrounded by double quotes
	return strings.Trim(tok, `"`), nil
}

func (x *SystemToken) elapsed() time.Duration {
	x.lock.RLock()
	rv := time.Since(x.ts).Abs()
	x.lock.RUnlock()
	return rv
}

func (x *SystemToken) renewRoutine() {
	for {
		if x.elapsed() < (systemTokenLifeTime / 2) {
			time.Sleep(systemTokenRetryTime)
			continue
		}

		changed, err := x.Renew()
		if err != nil {
			log.Printf("Sentry system token renew error: %v", err)
			time.Sleep(systemTokenRetryTime)
			continue
		}

		if changed {
			log.Printf("Sentry system token updated")
			time.Sleep(2 * systemTokenRetryTime)
			continue
		}

		time.Sleep(systemTokenRetryTime)
	}
}
