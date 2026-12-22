package main

import (
	"fmt"
	"os"
	"runtime"

	"github.com/ipinfo/cli/ipinfo/api"
	"github.com/ipinfo/go/v2/ipinfo"
)

var ii *ipinfo.Client

// prepareIpinfoClient creates the API client. tok is the --token flag value,
// if any; see resolveToken for where the token comes from otherwise.
func prepareIpinfoClient(tok string) (*ipinfo.Client, error) {
	var _ii *ipinfo.Client

	tok, _, err := resolveToken(tok)
	if err != nil {
		return nil, err
	}

	var cache *ipinfo.Cache
	if gConfig.CacheEnabled && !fNoCache {
		boltdbCache, err := NewBoltdbCache()
		if err != nil {
			fmt.Fprintf(os.Stderr, "warn: cache will not be used: %v\n", err)
		} else {
			cache = ipinfo.NewCache(boltdbCache)
		}
	}

	// init client.
	_ii = ipinfo.NewClient(nil, cache, tok)
	_ii.UserAgent = cliUserAgent()
	return _ii, nil
}

// prepareAPIClient creates the client for the endpoints the SDK doesn't
// cover, authenticating with tok.
func prepareAPIClient(tok string) *api.Client {
	client := api.NewClient(tok)
	client.UserAgent = cliUserAgent()
	return client
}

// cliUserAgent identifies the CLI in API requests.
func cliUserAgent() string {
	return fmt.Sprintf(
		"IPinfoCli/%s (os/%s - arch/%s)",
		version, runtime.GOOS, runtime.GOARCH,
	)
}
