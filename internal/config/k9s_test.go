// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package config_test

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/derailed/k9s/internal/config"
	"github.com/derailed/k9s/internal/config/data"
	"github.com/derailed/k9s/internal/config/mock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/cli-runtime/pkg/genericclioptions"
)

func TestK9sReload(t *testing.T) {
	config.AppConfigDir = "/tmp/k9s-test"

	cl, ct := "cl-1", "ct-1-1"

	uu := map[string]struct {
		k      *config.K9s
		cl, ct string
		err    error
	}{
		"no-context": {
			k: config.NewK9s(
				mock.NewMockConnection(),
				mock.NewMockKubeSettings(&genericclioptions.ConfigFlags{
					ClusterName: &cl,
					Context:     &ct,
				}),
			),
			err: errors.New(`no active context available`),
		},
		"set-context": {
			k: config.NewK9s(
				mock.NewMockConnection(),
				mock.NewMockKubeSettings(&genericclioptions.ConfigFlags{
					ClusterName: &cl,
					Context:     &ct,
				}),
			),
			ct: "ct-1-1",
			cl: "cl-1",
		},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			_, _ = u.k.ActivateContext(u.ct)
			assert.Equal(t, u.err, u.k.Reload())
			ct, err := u.k.ActiveContext()
			assert.Equal(t, u.err, err)
			if err == nil {
				assert.Equal(t, u.cl, ct.ClusterName)
			}
		})
	}
}

func TestK9sLogoConcurrentMerge(t *testing.T) {
	k := mock.NewMockConfig(t).K9s
	var wg sync.WaitGroup
	wg.Go(func() {
		for range 200 {
			k.Merge(&config.K9s{UI: config.UI{Logo: "GLOBAL"}})
		}
	})
	wg.Go(func() {
		for range 200 {
			assert.Contains(t, []string{"", "GLOBAL"}, k.Logo())
		}
	})
	wg.Wait()
}

func TestK9sLogoConcurrentReload(t *testing.T) {
	k := mock.NewMockConfig(t).K9s
	k.UI.Logo = "GLOBAL"
	_, err := k.ActivateContext("ct-1-1")
	require.NoError(t, err)
	var wg sync.WaitGroup
	wg.Go(func() {
		for range 100 {
			assert.NoError(t, k.Reload())
		}
	})
	wg.Go(func() {
		for range 200 {
			assert.Equal(t, "GLOBAL", k.Logo())
		}
	})
	wg.Wait()
}

func TestK9sMerge(t *testing.T) {
	cl, ct := "cl-1", "ct-1-1"

	uu := map[string]struct {
		k1, k2 *config.K9s
		ek     *config.K9s
	}{
		"no-opt": {
			k1: config.NewK9s(
				mock.NewMockConnection(),
				mock.NewMockKubeSettings(&genericclioptions.ConfigFlags{
					ClusterName: &cl,
					Context:     &ct,
				}),
			),
			ek: config.NewK9s(
				mock.NewMockConnection(),
				mock.NewMockKubeSettings(&genericclioptions.ConfigFlags{
					ClusterName: &cl,
					Context:     &ct,
				}),
			),
		},
		"override": {
			k1: &config.K9s{
				LiveViewAutoRefresh: false,
				ScreenDumpDir:       "",
				RefreshRate:         0,
				MaxConnRetry:        0,
				ReadOnly:            false,
				NoExitOnCtrlC:       false,
				UI:                  config.UI{},
				SkipLatestRevCheck:  false,
				DisablePodCounting:  false,
				ShellPod:            new(config.ShellPod),
				ImageScans:          config.ImageScans{},
				Logger:              config.Logger{},
				Thresholds:          nil,
			},
			k2: &config.K9s{
				LiveViewAutoRefresh: true,
				MaxConnRetry:        100,
				ShellPod:            config.NewShellPod(),
			},
			ek: &config.K9s{
				LiveViewAutoRefresh: true,
				ScreenDumpDir:       "",
				RefreshRate:         0,
				MaxConnRetry:        100,
				ReadOnly:            false,
				NoExitOnCtrlC:       false,
				UI:                  config.UI{},
				SkipLatestRevCheck:  false,
				DisablePodCounting:  false,
				ShellPod:            config.NewShellPod(),
				ImageScans:          config.ImageScans{},
				Logger:              config.Logger{},
				Thresholds:          nil,
			},
		},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			u.k1.Merge(u.k2)
			assert.Equal(t, u.ek, u.k1)
		})
	}
}

func TestContextScreenDumpDir(t *testing.T) {
	cfg := mock.NewMockConfig(t)
	_, err := cfg.K9s.ActivateContext("ct-1-1")

	require.NoError(t, err)
	require.NoError(t, cfg.Load("testdata/configs/k9s.yaml", true))
	assert.Equal(t, "/tmp/k9s-test/screen-dumps/cl-1/ct-1-1", cfg.K9s.ContextScreenDumpDir())
}

func TestAppScreenDumpDir(t *testing.T) {
	cfg := mock.NewMockConfig(t)

	require.NoError(t, cfg.Load("testdata/configs/k9s.yaml", true))
	assert.Equal(t, "/tmp/k9s-test/screen-dumps", cfg.K9s.AppScreenDumpDir())
}

func TestK9sLogo(t *testing.T) {
	cfg := mock.NewMockConfig(t)
	cfg.K9s.UI.Logo = "GLOBAL\nLOGO"

	assert.Equal(t, "GLOBAL\nLOGO", cfg.K9s.Logo())

	ct, err := cfg.K9s.ActivateContext("ct-1-1")
	require.NoError(t, err)
	assert.Equal(t, "GLOBAL\nLOGO", cfg.K9s.Logo())

	ct.Logo = "CTX\nLOGO"
	assert.Equal(t, "CTX\nLOGO", cfg.K9s.Logo())

	ct.Logo = "  \n\t"
	assert.Equal(t, "GLOBAL\nLOGO", cfg.K9s.Logo())

	cfg.K9s.UI.Logo = ""
	assert.Empty(t, cfg.K9s.Logo())
}

func TestActivateContextNilContextConfig(t *testing.T) {
	origContextsDir := config.AppContextsDir
	t.Cleanup(func() { config.AppContextsDir = origContextsDir })
	config.AppContextsDir = t.TempDir()

	cfgPath := filepath.Join(config.AppContextsDir, data.SanitizeContextSubpath("cl-1", "ct-1-1"), data.MainConfigFile)
	require.NoError(t, os.MkdirAll(filepath.Dir(cfgPath), data.DefaultDirMod))
	require.NoError(t, os.WriteFile(cfgPath, []byte("k9s: null\n"), 0o600))

	cl, ct := "cl-1", "ct-1-1"
	k := config.NewK9s(
		mock.NewMockConnection(),
		mock.NewMockKubeSettings(&genericclioptions.ConfigFlags{
			ClusterName: &cl,
			Context:     &ct,
		}),
	)

	got, err := k.ActivateContext(ct)
	require.NoError(t, err)
	require.NotNil(t, got)
}
