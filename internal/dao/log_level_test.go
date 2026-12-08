// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDetectLogLevel(t *testing.T) {
	uu := map[string]struct {
		line string
		e    LogLevel
	}{
		"json-string":       {`{"level":"error","msg":"boom"}`, LogLevelError},
		"json-upper":        {`{"Level":"WARNING","msg":"slow"}`, LogLevelWarn},
		"json-severity":     {`{"severity":"DEBUG","message":"x"}`, LogLevelDebug},
		"json-info":         {`{"level":"info","msg":"request error: ok"}`, LogLevelOther},
		"json-lvl":          {`{"lvl":"crit","msg":"x"}`, LogLevelError},
		"pino-warn":         {`{"level":40,"msg":"slow"}`, LogLevelWarn},
		"pino-fatal":        {`{"level":60,"msg":"dead"}`, LogLevelError},
		"pino-info":         {`{"level":30,"msg":"error in text"}`, LogLevelOther},
		"pino-truncated":    {`app: {"level":50,"msg":"trunc`, LogLevelError},
		"json-bad-number":   {`{"level":400,"msg":"error"}`, LogLevelOther},
		"klog-error":        {`E0627 12:00:00.000000       1 controller.go:42] sync failed`, LogLevelError},
		"klog-warn":         {`W1231 23:59:59.999999       1 x.go:1] careful`, LogLevelWarn},
		"klog-info":         {`I0627 12:00:00.000000       1 x.go:1] fine`, LogLevelOther},
		"klog-bad-month":    {`E1327 12:00:00.000000       1 x.go:1] nope`, LogLevelOther},
		"logfmt-error":      {`time=now level=error msg="db down"`, LogLevelError},
		"logfmt-debug":      {`ts=1 LEVEL=DEBUG msg=x`, LogLevelDebug},
		"text-leading":      {`ERROR something broke`, LogLevelError},
		"text-tab":          {"2026-01-01\twarn\tlow disk", LogLevelWarn},
		"text-zap":          {"2026-01-01T00:00:00.000Zerror\tboom", LogLevelError},
		"text-bracketed":    {`[debug] retrying after error`, LogLevelError},
		"text-leftmost-sp":  {`app debug: retrying after error`, LogLevelDebug},
		"text-substring":    {`no errors here`, LogLevelError}, // same false positive as sofka
		"text-plain":        {`GET /healthz 200`, LogLevelOther},
		"text-no-boundary":  {`terrorism`, LogLevelOther},
		"empty":             {``, LogLevelOther},
		"trace":             {`trace span started`, LogLevelDebug},
		"panic":             {`goroutine 1 [running]: panic: runtime error`, LogLevelError},
		"json-key-no-colon": {`{"level" "error"}`, LogLevelOther},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			assert.Equal(t, u.e, DetectLogLevel([]byte(u.line)))
		})
	}
}

func TestLogItemRenderLevelColors(t *testing.T) {
	lc := &LogLevelColors{Error: "red", Warn: "orange", Debug: "-"}
	uu := map[string]struct {
		bytes string
		lc    *LogLevelColors
		e     string
	}{
		"error": {
			bytes: "2026-01-01T00:00:00Z level=error msg=boom",
			lc:    lc,
			e:     "[red::]level=error msg=boom[-::]",
		},
		"warn": {
			bytes: `2026-01-01T00:00:00Z {"level":"warn"}`,
			lc:    lc,
			e:     `[orange::]{"level":"warn"}[-::]`,
		},
		"debug-default-color": {
			bytes: "2026-01-01T00:00:00Z level=debug msg=x",
			lc:    lc,
			e:     "level=debug msg=x",
		},
		"info": {
			bytes: "2026-01-01T00:00:00Z level=info msg=x",
			lc:    lc,
			e:     "level=info msg=x",
		},
		"ansi-kept": {
			bytes: "2026-01-01T00:00:00Z \x1b[31mERROR\x1b[0m boom",
			lc:    lc,
			e:     "\x1b[31mERROR\x1b[0m boom",
		},
		"disabled": {
			bytes: "2026-01-01T00:00:00Z level=error msg=boom",
			e:     "level=error msg=boom",
		},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			i := NewLogItemFromString(u.bytes)
			i.SingleContainer = true
			bb := bytes.NewBuffer(nil)
			i.render("", false, u.lc, bb)
			assert.Equal(t, u.e, bb.String())
		})
	}
}

func TestLogItemsLevelColorsOnlyAffectRender(t *testing.T) {
	ii := NewLogItems()
	ii.Add(NewLogItemFromString("2026-01-01T00:00:00Z level=error msg=boom"))
	ii.SetLevelColors(&LogLevelColors{Error: "red"})

	rendered := make([][]byte, 1)
	ii.Render(0, false, rendered)
	assert.Equal(t, "[red::]level=error msg=boom[-::]", string(rendered[0]))

	matched := make([][]byte, 1)
	ii.Lines(0, false, matched)
	assert.Equal(t, "level=error msg=boom", string(matched[0]))
}

func BenchmarkDetectLogLevel(b *testing.B) {
	lines := [][]byte{
		[]byte(`{"ts":"2026-01-01T00:00:00Z","level":"info","logger":"http","msg":"GET /api/v1/things 200","duration_ms":12}`),
		[]byte(`I0627 12:00:00.000000       1 reflector.go:255] Listing and watching *v1.Pod from pkg/mod/k8s.io/client-go`),
		[]byte(`10.0.0.1 - - [01/Jan/2026:00:00:00 +0000] "GET /healthz HTTP/1.1" 200 2 "-" "kube-probe/1.33"`),
	}
	b.ReportAllocs()
	for b.Loop() {
		for _, l := range lines {
			DetectLogLevel(l)
		}
	}
}
