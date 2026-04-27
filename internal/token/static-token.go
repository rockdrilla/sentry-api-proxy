package token

type StaticToken struct {
	tok string
}

func NewStaticToken(token string) TokenProvider {
	return &StaticToken{
		tok: token,
	}
}

func (x *StaticToken) IsStaticToken() bool {
	return true
}

func (x *StaticToken) IsSystemToken() bool {
	return false
}

// not supported
func (x *StaticToken) IsRenewable() bool {
	return false
}

// not supported
func (x *StaticToken) IsBackgroundRenewActive() bool {
	return false
}

func (x *StaticToken) Get() (string, error) {
	return x.tok, nil
}

// not supported
func (x *StaticToken) Renew() (changed bool, err error) {
	return false, nil
}

// not supported
func (x *StaticToken) BackgroundRenew() {
}
