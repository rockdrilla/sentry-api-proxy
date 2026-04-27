package httputil

import (
	"net/http"
)

func GenericError(w http.ResponseWriter, req *http.Request, code int) {
	GenericErrorEx(w, req, http.StatusText(code), code)
}

func GenericErrorEx(w http.ResponseWriter, req *http.Request, error string, code int) {
	if HttpWantsJSON(req, nil) {
		HttpErrorJSON(w, error, code)
	} else {
		http.Error(w, error, code)
	}
}
