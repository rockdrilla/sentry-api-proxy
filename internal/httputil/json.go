package httputil

import (
	"encoding/json"
	"net/http"
	"strings"
)

func MimeTypeIsLikeJSON(mimeType string) bool {
	// handle bare "application/json" and "application/jsonpath"
	if strings.HasPrefix(mimeType, "application/json") {
		return true
	}

	// handle things like "application/vcard+json"
	if strings.Contains(mimeType, "+json") {
		return true
	}

	return false
}

func HttpWantsJSON(req *http.Request, resp *http.Response) bool {
	var h []string

	h = nil
	if req != nil {
		h = req.Header.Values("Accept")
	}
	if len(h) != 0 {
		// inspect only first value
		for x := range strings.SplitSeq(h[0], ";") {
			for v := range strings.SplitSeq(x, ",") {
				v = strings.TrimSpace(v)

				// skip quality value (if any)
				if strings.HasPrefix(v, "q=") {
					continue
				}

				if MimeTypeIsLikeJSON(v) {
					return true
				}
			}

			// inspect only first value
			break
		}
	}

	h = nil
	if resp != nil {
		h = resp.Header.Values("Content-Type")
	}
	if len(h) != 0 {
		// inspect only first value
		for v := range strings.SplitSeq(h[0], ";") {
			v = strings.TrimSpace(v)

			if MimeTypeIsLikeJSON(v) {
				return true
			}

			// inspect only first value
			break
		}
	}

	return false
}

// used by HttpErrorJSON()
type errorMessageJSON struct {
	Error string `json:"error"`
}

// mimic net/http.Error()
func HttpErrorJSON(w http.ResponseWriter, error string, code int) {
	e := &errorMessageJSON{Error: error}
	b, err := json.Marshal(e)
	if err != nil {
		// things got broken in non-predictable way?..
		// log.Fatalf("json.Marshal() error: %v", err)

		// fallback to plaintext if JSON is somewhat broken
		http.Error(w, error, code)
		return
	}

	h := w.Header()

	// will be calculated later/automatically
	h.Del("Content-Length")

	h.Set("Content-Type", "application/json; charset=utf-8")
	h.Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(code)

	// TODO: dunno how to handle
	_, _ = w.Write(b)
}
