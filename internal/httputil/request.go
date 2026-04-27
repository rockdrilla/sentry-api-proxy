package httputil

import (
	"log"
	"net/http"
	"net/url"
	"strings"
)

func NewRequest(base *url.URL, method string, path string, query string) (*http.Request, error) {
	u := base.JoinPath(path)
	u.RawQuery = query

	rv, err := http.NewRequest(method, u.String(), nil)
	if err != nil {
		log.Printf("failed to create outgoing HTTP request: %v", err)
		return nil, err
	}

	return rv, nil
}

func WarpRequest(base *url.URL, req *http.Request) (*http.Request, error) {
	rv, err := NewRequest(base, req.Method, req.URL.Path, req.URL.RawQuery)
	if err != nil {
		return nil, err
	}

	rv.Body = req.Body
	rv.Header = req.Header.Clone()
	rv = rv.WithContext(req.Context())

	return rv, nil
}

func GetAuthBearer(req *http.Request) []string {
	if req == nil {
		return nil
	}

	h := req.Header.Values("Authorization")
	if len(h) == 0 {
		return nil
	}

	rv := make([]string, 0, len(h))
	uniq := make(map[string]bool)

	for _, v := range h {
		t, found := strings.CutPrefix(v, "Bearer ")
		if !found {
			continue
		}

		t = strings.TrimSpace(t)
		if t == "" {
			continue
		}

		_, seen := uniq[t]
		if seen {
			continue
		}
		uniq[t] = true

		rv = append(rv, t)
	}

	return rv
}
