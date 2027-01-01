// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

// Go 1.26 adds the SecP256r1MLKEM768 and SecP384r1MLKEM1024 hybrid post-quantum key
// exchanges to the default TLS ClientHello. Some private API-server load balancers
// reject that hello and close the connection, which surfaces as EOF on every request
// at startup (#4419). Restore the Go 1.24/1.25 key-exchange list; the X25519MLKEM768
// hybrid post-quantum exchange stays enabled. Users can opt back into the Go 1.26
// defaults with GODEBUG=tlssecpmlkem=1.
//
//go:debug tlssecpmlkem=0

package main

import (
	"flag"
	"os"

	"github.com/derailed/k9s/cmd"
	_ "k8s.io/client-go/plugin/pkg/client/auth"
	"k8s.io/klog/v2"
)

func init() {
	klog.InitFlags(nil)

	var logFile string
	for i, a := range os.Args {
		if a == "--logFile" && i+1 < len(os.Args) {
			logFile = os.Args[i+1]
			break
		}
	}
	if logFile != "" {
		if err := flag.Set("log_file", logFile); err != nil {
			panic(err)
		}
	}
	if err := flag.Set("logtostderr", "false"); err != nil {
		panic(err)
	}
	if err := flag.Set("alsologtostderr", "false"); err != nil {
		panic(err)
	}
	if err := flag.Set("stderrthreshold", "fatal"); err != nil {
		panic(err)
	}
	if err := flag.Set("v", "-10"); err != nil {
		panic(err)
	}
}

func main() {
	cmd.Execute()
}
