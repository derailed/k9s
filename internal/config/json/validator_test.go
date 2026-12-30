// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package json_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/derailed/k9s/internal/config/json"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidatePluginSnippet(t *testing.T) {
	plugPath := "testdata/plugins/snippet.yaml"
	bb, err := os.ReadFile(plugPath)
	require.NoError(t, err)

	p := json.NewValidator()
	require.NoError(t, p.Validate(json.PluginSchema, bb), plugPath)
}

func TestValidatePlugins(t *testing.T) {
	uu := map[string]struct {
		path, schema string
		err          string
	}{
		"cool": {
			path:   "testdata/plugins/cool.yaml",
			schema: json.PluginsSchema,
		},
		"toast": {
			path:   "testdata/plugins/toast.yaml",
			schema: json.PluginsSchema,
			err:    "scopes is required\nshortCut is required",
		},
		"cool-snippet": {
			path:   "testdata/plugins/snippet.yaml",
			schema: json.PluginSchema,
		},
		"cool-snippets": {
			path:   "testdata/plugins/snippets.yaml",
			schema: json.PluginMultiSchema,
		},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			bb, err := os.ReadFile(u.path)
			require.NoError(t, err)
			v := json.NewValidator()
			if err := v.Validate(u.schema, bb); err != nil {
				assert.Equal(t, u.err, err.Error())
			}
		})
	}
}

func TestValidatePluginDir(t *testing.T) {
	plugDir := "../../../plugins"
	ee, err := os.ReadDir(plugDir)
	require.NoError(t, err)
	for _, e := range ee {
		if e.IsDir() {
			continue
		}
		ext := filepath.Ext(e.Name())
		if ext == ".md" {
			continue
		}
		assert.Equal(t, ".yaml", ext, "expected yaml file: %q", e.Name())
		assert.NotContains(t, "_", e.Name(), "underscore in: %q", e.Name())
		bb, err := os.ReadFile(filepath.Join(plugDir, e.Name()))
		require.NoError(t, err)

		p := json.NewValidator()
		require.NoError(t, p.Validate(json.PluginsSchema, bb), e.Name())
	}
}

func TestValidateSkinDir(t *testing.T) {
	skinDir := "../../../skins"
	ee, err := os.ReadDir(skinDir)
	require.NoError(t, err)
	p := json.NewValidator()
	for _, e := range ee {
		if e.IsDir() {
			continue
		}
		ext := filepath.Ext(e.Name())
		assert.Equal(t, ".yaml", ext, "expected yaml file: %q", e.Name())
		assert.NotContains(t, "_", e.Name(), "underscore in: %q", e.Name())
		bb, err := os.ReadFile(filepath.Join(skinDir, e.Name()))
		require.NoError(t, err)
		require.NoError(t, p.Validate(json.SkinSchema, bb), e.Name())
	}
}

func TestValidateSkin(t *testing.T) {
	uu := map[string]struct {
		f   string
		err string
	}{
		"happy": {
			f: "testdata/skins/cool.yaml",
		},
		"toast": {
			f:   "testdata/skins/toast.yaml",
			err: `Additional property bodys is not allowed`,
		},
	}

	v := json.NewValidator()
	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			bb, err := os.ReadFile(u.f)
			require.NoError(t, err)
			if err := v.Validate(json.SkinSchema, bb); err != nil {
				assert.Equal(t, u.err, err.Error())
			}
		})
	}
}

func TestValidateK9s(t *testing.T) {
	uu := map[string]struct {
		f   string
		err string
	}{
		"happy": {
			f: "testdata/k9s/cool.yaml",
		},
		"toast": {
			f:   "testdata/k9s/toast.yaml",
			err: `Additional property shellPods is not allowed`,
		},
	}

	v := json.NewValidator()
	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			bb, err := os.ReadFile(u.f)
			require.NoError(t, err)
			if err := v.Validate(json.K9sSchema, bb); err != nil {
				assert.Equal(t, u.err, err.Error())
			}
		})
	}
}

func TestValidateContext(t *testing.T) {
	uu := map[string]struct {
		f   string
		err string
	}{
		"happy": {
			f: "testdata/context/cool.yaml",
		},
		"toast": {
			f: "testdata/context/toast.yaml",
			err: `Additional property fred is not allowed
Additional property namespaces is not allowed`,
		},
	}

	v := json.NewValidator()
	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			bb, err := os.ReadFile(u.f)
			require.NoError(t, err)
			if err := v.Validate(json.ContextSchema, bb); err != nil {
				assert.Equal(t, u.err, err.Error())
			}
		})
	}
}

func TestValidateAliases(t *testing.T) {
	uu := map[string]struct {
		f   string
		err string
	}{
		"happy": {
			f: "testdata/aliases/cool.yaml",
		},
		"toast": {
			f: "testdata/aliases/toast.yaml",
			err: `Additional property alias is not allowed
aliases is required`,
		},
	}

	v := json.NewValidator()
	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			bb, err := os.ReadFile(u.f)
			require.NoError(t, err)
			if err := v.Validate(json.AliasesSchema, bb); err != nil {
				assert.Equal(t, u.err, err.Error())
			}
		})
	}
}

func TestValidateViews(t *testing.T) {
	uu := map[string]struct {
		f   string
		err string
	}{
		"happy": {
			f: "testdata/views/cool.yaml",
		},
		"toast": {
			f: "testdata/views/toast.yaml",
			err: `Additional property cols is not allowed
Additional property sortCol is not allowed
Invalid type. Expected: object, given: null
columns is required`,
		},
	}

	v := json.NewValidator()
	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			bb, err := os.ReadFile(u.f)
			require.NoError(t, err)
			if err := v.Validate(json.ViewsSchema, bb); err != nil {
				assert.Equal(t, u.err, err.Error())
			}
		})
	}
}

func TestValidateSkinStatusAddColorType(t *testing.T) {
	bb := []byte("k9s:\n  frame:\n    status:\n      addColor: 1\n")

	err := json.NewValidator().Validate(json.SkinSchema, bb)
	require.Error(t, err)
	assert.Equal(t, "Invalid type. Expected: string, given: integer", err.Error())
}

func TestValidateSkinViewsTypes(t *testing.T) {
	uu := map[string]string{
		"table":  "k9s:\n  views:\n    table:\n      fgColor: 1\n",
		"header": "k9s:\n  views:\n    table:\n      header:\n        sorterColor: 1\n",
		"xray":   "k9s:\n  views:\n    xray:\n      cursorColor: 1\n",
		"yaml":   "k9s:\n  views:\n    yaml:\n      keyColor: 1\n",
		"logs":   "k9s:\n  views:\n    logs:\n      indicator:\n        toggleOnColor: 1\n",
	}

	for k, raw := range uu {
		t.Run(k, func(t *testing.T) {
			err := json.NewValidator().Validate(json.SkinSchema, []byte(raw))
			require.Error(t, err)
			assert.Equal(t, "Invalid type. Expected: string, given: integer", err.Error())
		})
	}
}

func TestValidateExistingSkinTypes(t *testing.T) {
	uu := map[string]string{
		"body.logoColorMsg":          "k9s: {body: {logoColorMsg: %s}}",
		"body.logoColorInfo":         "k9s: {body: {logoColorInfo: %s}}",
		"body.logoColorWarn":         "k9s: {body: {logoColorWarn: %s}}",
		"body.logoColorError":        "k9s: {body: {logoColorError: %s}}",
		"prompt.border.command":      "k9s: {prompt: {border: {command: %s}}}",
		"prompt.border.default":      "k9s: {prompt: {border: {default: %s}}}",
		"frame.border.focusColor":    "k9s: {frame: {border: {focusColor: %s}}}",
		"frame.crumbs.bgColor":       "k9s: {frame: {crumbs: {bgColor: %s}}}",
		"frame.status.pendingColor":  "k9s: {frame: {status: {pendingColor: %s}}}",
		"views.charts.dialBgColor":   "k9s: {views: {charts: {dialBgColor: %s}}}",
		"views.charts.chartBgColor":  "k9s: {views: {charts: {chartBgColor: %s}}}",
		"views.charts.focusFgColor":  "k9s: {views: {charts: {focusFgColor: %s}}}",
		"views.charts.focusBgColor":  "k9s: {views: {charts: {focusBgColor: %s}}}",
		"views.picker.mainColor":     "k9s: {views: {picker: {mainColor: %s}}}",
		"views.picker.focusColor":    "k9s: {views: {picker: {focusColor: %s}}}",
		"views.picker.shortcutColor": "k9s: {views: {picker: {shortcutColor: %s}}}",
	}
	v := json.NewValidator()
	for k, raw := range uu {
		t.Run(k, func(t *testing.T) {
			require.NoError(t, v.Validate(json.SkinSchema, []byte(fmt.Sprintf(raw, "default"))))
			require.ErrorContains(t, v.Validate(json.SkinSchema, []byte(fmt.Sprintf(raw, "123"))),
				"Invalid type. Expected: string, given: integer")
		})
	}
	t.Run("frame.menu.fgStyle", func(t *testing.T) {
		require.NoError(t, v.Validate(json.SkinSchema, []byte("k9s: {frame: {menu: {fgStyle: bold}}}")))
		require.ErrorContains(t, v.Validate(json.SkinSchema, []byte("k9s: {frame: {menu: {fgStyle: 123}}}")),
			"Invalid type. Expected: string, given: integer")
	})
	t.Run("views.charts.resourceColors", func(t *testing.T) {
		const raw = "k9s: {views: {charts: {resourceColors: %s}}}"
		for _, good := range []string{"{}", "{cpu: [default, red], 'v1/pods': []}"} {
			require.NoError(t, v.Validate(json.SkinSchema, []byte(fmt.Sprintf(raw, good))))
		}
		for _, bad := range []string{"red", "{cpu: red}", "{cpu: [red, 123]}"} {
			require.Error(t, v.Validate(json.SkinSchema, []byte(fmt.Sprintf(raw, bad))), bad)
		}
	})
	for k, raw := range map[string]string{
		"prompt.border": "k9s: {prompt: {border: red}}",
		"views.picker":  "k9s: {views: {picker: red}}",
	} {
		t.Run(k, func(t *testing.T) {
			require.ErrorContains(t, v.Validate(json.SkinSchema, []byte(raw)),
				"Invalid type. Expected: object, given: string")
		})
	}
}

func TestValidateSkinSchemaCompatibility(t *testing.T) {
	// Keep accepting the two previously documented schema properties and
	// unknown nested properties; this change only adds known types.
	bb := []byte("k9s: {frame: {border: {bgColor: default, customColor: red}, crumbs: {keyColor: red}}}")
	require.NoError(t, json.NewValidator().Validate(json.SkinSchema, bb))
}
