package middleware

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testField      = "website"
	testSuccessMsg = "Спасибо! Ваше сообщение принято."
	testHandlerOut = "handler called"
)

// TestHoneypot covers the main behaviour matrix: which requests pass through
// to the next handler and which are silently blocked.
func TestHoneypot(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		method string
		target string
		form   url.Values
		isAJAX bool

		wantNextCalled bool   // true for valid requests, false when blocked as spam
		wantStatus     int    // expected HTTP status code
		wantBody       string // exact match, empty to skip
		wantBodySubstr string // substring match, empty to skip
		wantLocation   string // Location header, empty to skip
		wantFormName   string // value of "name" seen by the next handler
	}{
		{
			name:           "GET passes through",
			method:         http.MethodGet,
			target:         "/order",
			wantNextCalled: true,
			wantStatus:     http.StatusOK,
			wantBody:       testHandlerOut,
		},
		{
			name:           "GET with filled honeypot in query is not treated as spam",
			method:         http.MethodGet,
			target:         "/order?website=https://example.com",
			wantNextCalled: true,
			wantStatus:     http.StatusOK,
			wantBody:       testHandlerOut,
		},
		{
			name:           "POST with empty honeypot passes through",
			method:         http.MethodPost,
			target:         "/order",
			form:           url.Values{"name": {"Алексей"}, testField: {""}},
			wantNextCalled: true,
			wantStatus:     http.StatusOK,
			wantBody:       testHandlerOut,
			wantFormName:   "Алексей",
		},
		{
			name:           "POST without honeypot field passes through",
			method:         http.MethodPost,
			target:         "/order",
			form:           url.Values{"name": {"Алексей"}},
			wantNextCalled: true,
			wantStatus:     http.StatusOK,
			wantBody:       testHandlerOut,
			wantFormName:   "Алексей",
		},
		{
			name:           "POST with whitespace-only honeypot passes through",
			method:         http.MethodPost,
			target:         "/order",
			form:           url.Values{"name": {"Алексей"}, testField: {"   "}},
			wantNextCalled: true,
			wantStatus:     http.StatusOK,
			wantBody:       testHandlerOut,
			wantFormName:   "Алексей",
		},
		{
			name:           "POST with honeypot only in query string passes through",
			method:         http.MethodPost,
			target:         "/order?website=https://example.com",
			form:           url.Values{"name": {"Алексей"}},
			wantNextCalled: true,
			wantStatus:     http.StatusOK,
			wantBody:       testHandlerOut,
			wantFormName:   "Алексей",
		},
		{
			name:           "POST with filled honeypot redirects without calling handler",
			method:         http.MethodPost,
			target:         "/order",
			form:           url.Values{"name": {"Spam Bot"}, testField: {"https://example.com"}},
			wantNextCalled: false,
			wantStatus:     http.StatusSeeOther,
			wantLocation:   "/order",
		},
		{
			name:           "AJAX POST with filled honeypot returns fake success without calling handler",
			method:         http.MethodPost,
			target:         "/order",
			form:           url.Values{"name": {"Spam Bot"}, testField: {"https://example.com"}},
			isAJAX:         true,
			wantNextCalled: false,
			wantStatus:     http.StatusOK,
			wantBodySubstr: testSuccessMsg,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var (
				nextCalled bool
				gotName    string
			)
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				nextCalled = true
				gotName = r.PostFormValue("name") // body must still be readable
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(testHandlerOut))
			})

			handler := Honeypot(testField, testSuccessMsg)(next)

			req := httptest.NewRequest(tt.method, tt.target, strings.NewReader(tt.form.Encode()))
			if tt.method == http.MethodPost {
				req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			}
			if tt.isAJAX {
				req.Header.Set("X-Requested-With", "XMLHttpRequest")
			}

			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			assert.Equal(t, tt.wantNextCalled, nextCalled, "next handler call")
			assert.Equal(t, tt.wantStatus, rec.Code, "status code")
			assert.Equal(t, tt.wantFormName, gotName, "form value forwarded to next handler")

			if tt.wantBody != "" {
				assert.Equal(t, tt.wantBody, rec.Body.String())
			}
			if tt.wantBodySubstr != "" {
				assert.Contains(t, rec.Body.String(), tt.wantBodySubstr)
			}
			if tt.wantLocation != "" {
				assert.Equal(t, tt.wantLocation, rec.Header().Get("Location"))
			}
		})
	}
}

// TestHoneypot_AJAXResponse pins the exact fake-success payload and headers.
func TestHoneypot_AJAXResponse(t *testing.T) {
	t.Parallel()

	h := Honeypot(testField, testSuccessMsg)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("next handler must not be called")
	}))

	req := httptest.NewRequest(http.MethodPost, "/order",
		strings.NewReader(url.Values{testField: {"spam"}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("X-Requested-With", "XMLHttpRequest")

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "text/html; charset=utf-8", rec.Header().Get("Content-Type"))
	assert.Equal(t, `<p>`+testSuccessMsg+`</p><script>var statSend = true;</script>`, rec.Body.String())
}

// TestHoneypot_Multipart: bots sending multipart/form-data must not bypass the trap.
func TestHoneypot_Multipart(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	require.NoError(t, mw.WriteField("name", "Spam Bot"))
	require.NoError(t, mw.WriteField(testField, "https://example.com"))
	require.NoError(t, mw.Close())

	var nextCalled bool
	h := Honeypot(testField, testSuccessMsg)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		nextCalled = true
	}))

	req := httptest.NewRequest(http.MethodPost, "/order", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	assert.False(t, nextCalled, "multipart spam must be blocked")
	assert.Equal(t, http.StatusSeeOther, rec.Code)
}

// TestHoneypot_MalformedBodyDoesNotBypass: a broken body must not be a way around the trap.
func TestHoneypot_MalformedBodyDoesNotBypass(t *testing.T) {
	t.Parallel()

	var nextCalled bool
	h := Honeypot(testField, testSuccessMsg)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		nextCalled = true
	}))

	// %zz is an invalid percent-escape, so ParseForm returns an error,
	// but the honeypot value before it is still parsed.
	body := "website=https%3A%2F%2Fexample.com&junk=%zz"
	req := httptest.NewRequest(http.MethodPost, "/order", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	assert.False(t, nextCalled, "malformed body must not bypass the honeypot")
}

// TestHoneypot_CustomFieldName verifies that fieldName is actually used, not hardcoded.
func TestHoneypot_CustomFieldName(t *testing.T) {
	t.Parallel()

	var nextCalled bool
	h := Honeypot("url", testSuccessMsg)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		nextCalled = true
	}))

	// "website" is not the honeypot field when fieldName is "url".
	req := httptest.NewRequest(http.MethodPost, "/order",
		strings.NewReader(url.Values{"website": {"x"}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	h.ServeHTTP(httptest.NewRecorder(), req)

	assert.True(t, nextCalled)
}
