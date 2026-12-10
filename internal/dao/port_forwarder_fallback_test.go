// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/portforward"
)

// A role that grants only `create` on pods/portforward gets a 403 on the WebSocket
// handshake (a GET). The dial must then fall back to SPDY (a POST).
func TestShouldFallbackToSPDY_ForbiddenWebSocketHandshake(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "forbidden", http.StatusForbidden)
	}))
	defer srv.Close()

	u, err := url.Parse(srv.URL)
	require.NoError(t, err)
	d, err := portforward.NewSPDYOverWebsocketDialer(u, &rest.Config{Host: srv.URL})
	require.NoError(t, err)

	_, _, err = d.Dial(portforward.PortForwardProtocolV1Name)
	require.Error(t, err)
	assert.True(t, shouldFallbackToSPDY(err), "unexpected error: %v", err)
}

func TestShouldFallbackToSPDY_Unrelated(t *testing.T) {
	assert.False(t, shouldFallbackToSPDY(nil))
	assert.False(t, shouldFallbackToSPDY(assert.AnError))
}
