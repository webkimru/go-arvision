// Package middleware provides custom HTTP middlewares for request processing.
package middleware

import (
	"net/http"
	"strings"

	"github.com/webkimru/go-web-starter/pkg/logger"
)

const maxFormSize = 10 << 20 // 10 MB limit to protect limited VPS memory from oversized POST payloads

// MethodOverride allows standard HTML forms (which only support GET and POST)
// to emulate PUT, PATCH, and DELETE requests via a hidden "_method" input field.
func MethodOverride(l *logger.Log) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodPost {
				r.Body = http.MaxBytesReader(w, r.Body, maxFormSize)

				if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
					if err := r.ParseMultipartForm(maxFormSize); err != nil {
						l.Warnf("middleware - MethodOverride - r.ParseMultipartForm: %v", err)
						w.WriteHeader(http.StatusBadRequest)
						return
					}
				} else if err := r.ParseForm(); err != nil {
					l.Warnf("middleware - MethodOverride - r.ParseForm: %v", err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}

				method := strings.ToUpper(r.FormValue("_method"))
				switch method {
				case http.MethodPut, http.MethodPatch, http.MethodDelete:
					r.Method = method
				}
			}

			next.ServeHTTP(w, r)
		})
	}
}
