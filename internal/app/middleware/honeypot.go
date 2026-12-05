package middleware

import (
	"net/http"
	"strings"
)

// Honeypot silently blocks spam submissions when the hidden trap field in POST body is filled.
func Honeypot(fieldName string, successMsg string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodPost {
				// PostFormValue parses both application/x-www-form-urlencoded and multipart/form-data,
				// ignores URL query parameters, and still reads parsed fields even if a later field is malformed.
				if strings.TrimSpace(r.PostFormValue(fieldName)) != "" {
					if IsAJAX(r) {
						w.Header().Set("Content-Type", "text/html; charset=utf-8")
						_, _ = w.Write([]byte(`<p>` + successMsg + `</p><script>var statSend = true;</script>`))
						return
					}
					http.Redirect(w, r, r.URL.Path, http.StatusSeeOther)
					return
				}
			}

			next.ServeHTTP(w, r)
		})
	}
}
