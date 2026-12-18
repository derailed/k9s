// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/derailed/k9s/internal/client"
	"github.com/derailed/k9s/internal/config"
	"github.com/derailed/k9s/internal/view"
	"github.com/derailed/tcell/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

// TestCommunityPluginShortcuts ensures the plugins/*.yaml files don't bind a
// key every resource view already owns without setting override, since k9s
// refuses such a plugin when the file is loaded.
func TestCommunityPluginShortcuts(t *testing.T) {
	v := view.NewOwnerExtender(view.NewBrowser(client.CmGVR))
	require.NoError(t, v.Init(makeCtx(t)))

	ff, err := filepath.Glob(filepath.Join("..", "..", "plugins", "*.yaml"))
	require.NoError(t, err)
	require.NotEmpty(t, ff)

	for _, f := range ff {
		t.Run(filepath.Base(f), func(t *testing.T) {
			bb, err := os.ReadFile(f)
			require.NoError(t, err)
			var pp config.Plugins
			require.NoError(t, yaml.Unmarshal(bb, &pp))

			for name, p := range pp.Plugins {
				if p.Override {
					continue
				}
				key, ok := keyFor(p.ShortCut)
				require.True(t, ok, "plugin %q has an invalid shortCut %q", name, p.ShortCut)
				a, ok := v.Actions().Get(key)
				assert.False(t, ok, "plugin %q key %q conflicts with built-in %q (set override: true or pick another key)", name, p.ShortCut, a.Description)
			}
		})
	}
}

func keyFor(s string) (tcell.Key, bool) {
	for k, n := range tcell.KeyNames {
		if n == s {
			return k, true
		}
	}

	return 0, false
}
