package middleware

import (
	"net/http"
	"strings"
)

// IsAJAX reports whether the request was initiated via XMLHttpRequest.
func IsAJAX(r *http.Request) bool {
	return strings.EqualFold(r.Header.Get("X-Requested-With"), "XMLHttpRequest")
}
