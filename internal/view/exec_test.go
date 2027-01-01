// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"testing"

	"github.com/derailed/k9s/internal/config"
	"github.com/stretchr/testify/assert"
	v1 "k8s.io/api/core/v1"
)

func TestAsResource(t *testing.T) {
	uu := map[string]struct {
		limits config.Limits
		want   map[v1.ResourceName]string
	}{
		"both-valid": {
			limits: config.Limits{v1.ResourceCPU: "200m", v1.ResourceMemory: "256Mi"},
			want:   map[v1.ResourceName]string{v1.ResourceCPU: "200m", v1.ResourceMemory: "256Mi"},
		},
		"cpu-only": {
			limits: config.Limits{v1.ResourceCPU: "200m"},
			want:   map[v1.ResourceName]string{v1.ResourceCPU: "200m"},
		},
		"invalid-value": {
			limits: config.Limits{v1.ResourceCPU: "foo", v1.ResourceMemory: "256Mi"},
			want:   map[v1.ResourceName]string{v1.ResourceMemory: "256Mi"},
		},
		"empty": {
			limits: config.Limits{},
			want:   map[v1.ResourceName]string{},
		},
	}

	for k, u := range uu {
		t.Run(k, func(t *testing.T) {
			var got v1.ResourceRequirements
			assert.NotPanics(t, func() { got = asResource(u.limits) })
			assert.Len(t, got.Limits, len(u.want))
			for name, want := range u.want {
				q, ok := got.Limits[name]
				assert.True(t, ok)
				assert.Equal(t, want, q.String())
			}
		})
	}
}

func TestShellQuote(t *testing.T) {
	uu := map[string]struct {
		goos  string
		input string
		e     string
	}{
		"no-special-chars": {
			input: "simple",
			e:     "simple",
		},
		"path-with-spaces": {
			input: "/tmp/my editor/vi",
			e:     `"/tmp/my editor/vi"`,
		},
		"arg-with-spaces": {
			input: "set number",
			e:     `"set number"`,
		},
		"with-double-quotes": {
			input: `path"with"quotes`,
			e:     `"path\"with\"quotes"`,
		},
		"with-backslash": {
			input: `path\with\backslash`,
			e:     `"path\\with\\backslash"`,
		},
		"with-tabs": {
			input: "path\twith\ttabs",
			e:     "\"path\twith\ttabs\"",
		},
		"windows-path": {
			goos:  "windows",
			input: `C:\tools\hx.exe`,
			e:     `C:\tools\hx.exe`,
		},
		"windows-path-with-spaces": {
			goos:  "windows",
			input: `C:\Program Files\tool\hx.exe`,
			e:     `"C:\Program Files\tool\hx.exe"`,
		},
	}

	for k, u := range uu {
		t.Run(k, func(t *testing.T) {
			goos := u.goos
			if goos == "" {
				goos = "linux"
			}
			assert.Equal(t, u.e, shellQuote(goos, u.input))
		})
	}
}
