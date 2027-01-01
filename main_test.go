// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package main

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestClientHelloOffersPreGo126Groups guards issue #4419: Go 1.26 adds the
// SecP256r1MLKEM768 and SecP384r1MLKEM1024 hybrid post-quantum key exchanges to the
// default TLS ClientHello, and some private API-server load balancers reject that
// hello (EOF at startup). main.go's //go:debug tlssecpmlkem=0 directive keeps the
// pre-Go 1.26 key-exchange list while leaving X25519MLKEM768 enabled.
func TestClientHelloOffersPreGo126Groups(t *testing.T) {
	groups := make(chan []tls.CurveID, 1)
	srv := httptest.NewUnstartedServer(http.NotFoundHandler())
	srv.TLS = &tls.Config{
		GetConfigForClient: func(hello *tls.ClientHelloInfo) (*tls.Config, error) {
			select {
			case groups <- hello.SupportedCurves:
			default:
			}
			return nil, nil
		},
	}
	srv.StartTLS()
	defer srv.Close()

	tr := &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}
	defer tr.CloseIdleConnections()
	if resp, err := (&http.Client{Transport: tr}).Get(srv.URL); err == nil {
		resp.Body.Close()
	}

	got := <-groups
	var sawX25519MLKEM768 bool
	for _, c := range got {
		switch c {
		case tls.SecP256r1MLKEM768, tls.SecP384r1MLKEM1024:
			t.Fatalf("default TLS ClientHello offers %v; want the pre-Go 1.26 key-exchange list", c)
		case tls.X25519MLKEM768:
			sawX25519MLKEM768 = true
		}
	}
	if !sawX25519MLKEM768 {
		t.Fatalf("default TLS ClientHello %v is missing X25519MLKEM768", got)
	}
}
