package token

type TokenProvider interface {
	IsStaticToken() bool
	IsSystemToken() bool
	IsRenewable() bool
	IsBackgroundRenewActive() bool

	Get() (string, error)
	Renew() (changed bool, err error)
	BackgroundRenew()
}
