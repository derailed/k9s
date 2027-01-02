// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package perf

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/derailed/k9s/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBenchmarkRequestHeaders(t *testing.T) {
	uu := map[string]struct {
		auth    config.Auth
		headers http.Header
		e       http.Header
	}{
		"none": {
			e: http.Header{"User-Agent": {"k9s/v1"}},
		},
		"auth": {
			auth: config.Auth{User: "fred", Password: "blee"},
			e: http.Header{
				"Authorization": {"Basic ZnJlZDpibGVl"},
				"User-Agent":    {"k9s/v1"},
			},
		},
		"auth-and-headers": {
			auth:    config.Auth{User: "fred", Password: "blee"},
			headers: http.Header{"Accept": {"text/html"}, "User-Agent": {"duh"}},
			e: http.Header{
				"Accept":        {"text/html"},
				"Authorization": {"Basic ZnJlZDpibGVl"},
				"User-Agent":    {"duh k9s/v1"},
			},
		},
		"auth-header-wins": {
			auth:    config.Auth{User: "fred", Password: "blee"},
			headers: http.Header{"Authorization": {"Bearer duh"}},
			e: http.Header{
				"Authorization": {"Bearer duh"},
				"User-Agent":    {"k9s/v1"},
			},
		},
	}

	for k, u := range uu {
		t.Run(k, func(t *testing.T) {
			var got http.Header
			srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				got = r.Header
			}))
			defer srv.Close()

			cfg := config.DefaultBenchSpec()
			cfg.C, cfg.N = 1, 1
			cfg.Auth, cfg.HTTP.Headers = u.auth, u.headers.Clone()

			b, err := NewBenchmark(srv.URL, "v1", &cfg)
			require.NoError(t, err)
			b.worker.Writer = io.Discard
			b.worker.Run()

			got.Del("Accept-Encoding")
			got.Del("Content-Length")
			assert.Equal(t, u.e, got)
			assert.Equal(t, u.headers, cfg.HTTP.Headers)
		})
	}
}
