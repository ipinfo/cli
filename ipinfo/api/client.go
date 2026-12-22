// Package api calls the IPinfo endpoints the CLI needs that the ipinfo Go SDK
// doesn't cover: the token details at /me and the database downloads.
package api

import (
	"encoding/json"
	"errors"
	"net/http"
)

// The endpoints are split between two hosts.
const (
	// DefaultSiteURL serves the account and data endpoints: /me and the
	// database downloads under /data.
	DefaultSiteURL = "https://ipinfo.io"

	// DefaultAPIURL serves the lookup endpoints: /lite, /lookup and /batch.
	DefaultAPIURL = "https://api.ipinfo.io"
)

// Client makes requests to the IPinfo endpoints.
type Client struct {
	// SiteURL is the root of the endpoints on ipinfo.io.
	SiteURL string

	// APIURL is the root of the endpoints on api.ipinfo.io.
	APIURL string

	// Token, when set, is sent in the Authorization header. It's never put
	// in the URL, where it would end up in logs.
	Token string

	// UserAgent, when set, is sent with every request.
	UserAgent string

	// HTTPClient sends the requests.
	HTTPClient *http.Client
}

// NewClient returns a client for the production endpoints that authenticates
// with token.
func NewClient(token string) *Client {
	return &Client{
		SiteURL:    DefaultSiteURL,
		APIURL:     DefaultAPIURL,
		Token:      token,
		HTTPClient: newHTTPClient(),
	}
}

// newHTTPClient returns an HTTP client that drops the Authorization header
// when following redirects.
//
// Database downloads redirect to signed URLs on dl.ipinfo.io and
// dl.assets.ipinfo.io. Go keeps the header on redirects to subdomains of the
// original host, so it would otherwise send the token along with an already
// signed URL.
func newHTTPClient() *http.Client {
	return &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return errors.New("stopped after 10 redirects")
			}
			req.Header.Del("Authorization")
			return nil
		},
	}
}

// get makes a GET request to url. It returns the response only when the
// request succeeded, and an *Error when the API answered with an error.
func (c *Client) get(url string) (*http.Response, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	if c.UserAgent != "" {
		req.Header.Set("User-Agent", c.UserAgent)
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}

	if res.StatusCode < 200 || res.StatusCode > 299 {
		defer res.Body.Close()
		return nil, newError(res)
	}

	return res, nil
}

// getJSON makes a GET request to url and decodes the JSON answer into v.
func (c *Client) getJSON(url string, v any) error {
	res, err := c.get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	return json.NewDecoder(res.Body).Decode(v)
}
