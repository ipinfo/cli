package api

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

// newTestClient returns a client that sends requests for both hosts to srv,
// authenticating with token.
func newTestClient(srv *httptest.Server, token string) *Client {
	client := NewClient(token)
	client.SiteURL = srv.URL
	client.APIURL = srv.URL
	return client
}

func TestNewClientUsesProductionHosts(t *testing.T) {
	client := NewClient("secret-token")
	assert.Equal(t, "https://ipinfo.io", client.SiteURL)
	assert.Equal(t, "https://api.ipinfo.io", client.APIURL)
}

func TestClientSendsTokenInHeader(t *testing.T) {
	var auth, query, userAgent string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		query = r.URL.RawQuery
		userAgent = r.Header.Get("User-Agent")
		w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	client := newTestClient(srv, "secret-token")
	client.UserAgent = "IPinfoCli/test"

	_, err := client.Me()
	assert.NoError(t, err)
	assert.Equal(t, "Bearer secret-token", auth)
	assert.Empty(t, query)
	assert.Equal(t, "IPinfoCli/test", userAgent)
}

func TestClientWithoutToken(t *testing.T) {
	var auth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	_, err := newTestClient(srv, "").Me()
	assert.NoError(t, err)
	assert.Empty(t, auth)
}

// Downloads redirect to signed URLs on subdomains of ipinfo.io, where Go
// keeps the header. Both test servers listen on 127.0.0.1, which Go also
// treats as the same host, so the header only goes missing if the client
// drops it.
func TestClientDropsTokenOnRedirect(t *testing.T) {
	var redirectedAuth string
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		redirectedAuth = r.Header.Get("Authorization")
		w.Write([]byte("database"))
	}))
	defer target.Close()

	var originAuth string
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		originAuth = r.Header.Get("Authorization")
		http.Redirect(w, r, target.URL+"/signed?sig=abc", http.StatusFound)
	}))
	defer origin.Close()

	body, err := newTestClient(origin, "secret-token").DownloadDatabase("free/country.mmdb")
	if err != nil {
		t.Fatalf("DownloadDatabase: %v", err)
	}
	defer body.Close()

	data, err := io.ReadAll(body)
	assert.NoError(t, err)
	assert.Equal(t, "database", string(data))
	assert.Equal(t, "Bearer secret-token", originAuth)
	assert.Empty(t, redirectedAuth)
}

func TestMe(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/me", r.URL.Path)
		w.Write([]byte(`{
			"token": "secret-token",
			"requests": {"day": 1, "month": 2, "limit": 50000, "remaining": 49998},
			"features": {"asn": {"daily": 0, "monthly": 1000}}
		}`))
	}))
	defer srv.Close()

	me, err := newTestClient(srv, "secret-token").Me()
	if err != nil {
		t.Fatalf("Me: %v", err)
	}
	assert.Equal(t, Requests{Day: 1, Month: 2, Limit: 50000, Remaining: 49998}, me.Requests)
	assert.Equal(t, Limit{Monthly: 1000}, me.Features.Asn)
}

func TestDatabaseChecksums(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/data/free/country.mmdb/checksums", r.URL.Path)
		w.Write([]byte(`{"checksums": {"md5": "a", "sha1": "b", "sha256": "c"}}`))
	}))
	defer srv.Close()

	checksums, err := newTestClient(srv, "secret-token").DatabaseChecksums("free/country.mmdb")
	if err != nil {
		t.Fatalf("DatabaseChecksums: %v", err)
	}
	assert.Equal(t, &Checksums{MD5: "a", SHA1: "b", SHA256: "c"}, checksums)
}

// The API's error answers differ by endpoint.
func TestClientReturnsAPIErrors(t *testing.T) {
	tests := []struct {
		name        string
		status      int
		body        string
		wantMessage string
		wantAuth    bool
	}{
		{
			name:        "detailed error",
			status:      http.StatusForbidden,
			body:        `{"status": 403, "error": {"title": "Unknown token", "message": "Please check your token."}}`,
			wantMessage: "Unknown token: Please check your token.",
			wantAuth:    true,
		},
		{
			name:        "error string",
			status:      http.StatusBadRequest,
			body:        `{"error": "API token required to view token details."}`,
			wantMessage: "API token required to view token details.",
		},
		{
			name:        "plain text",
			status:      http.StatusUnauthorized,
			body:        "Unauthorized",
			wantMessage: "Unauthorized",
			wantAuth:    true,
		},
		{
			name:        "HTML page",
			status:      http.StatusBadGateway,
			body:        "<html><body>Bad gateway</body></html>",
			wantMessage: "502 Bad Gateway",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.status)
				w.Write([]byte(tt.body))
			}))
			defer srv.Close()

			_, err := newTestClient(srv, "secret-token").Me()

			var apiErr *Error
			if !errors.As(err, &apiErr) {
				t.Fatalf("Me returned %v, want an *Error", err)
			}
			assert.Equal(t, tt.status, apiErr.StatusCode)
			assert.Equal(t, tt.wantMessage, apiErr.Error())
			assert.Equal(t, tt.wantAuth, IsAuthError(err))
			assert.Equal(t, tt.wantAuth, IsAuthError(fmt.Errorf("wrapped: %w", err)))
		})
	}
}

func TestDownloadDatabaseReturnsAPIErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte("Unauthorized"))
	}))
	defer srv.Close()

	body, err := newTestClient(srv, "bad-token").DownloadDatabase("free/country.mmdb")
	assert.Nil(t, body)
	assert.True(t, IsAuthError(err))
}
