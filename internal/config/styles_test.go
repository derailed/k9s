// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/derailed/k9s/internal/config"
	"github.com/derailed/tcell/v2"
	"github.com/derailed/tview"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewStyle(t *testing.T) {
	s := config.NewStyles()

	assert.Equal(t, config.Color("black"), s.K9s.Body.BgColor)
	assert.Equal(t, config.Color("cadetblue"), s.K9s.Body.FgColor)
	assert.Equal(t, config.Color("lightskyblue"), s.K9s.Frame.Status.NewColor)
}

func TestColor(t *testing.T) {
	uu := map[string]tcell.Color{
		"blah":    tcell.ColorDefault,
		"blue":    tcell.ColorBlue.TrueColor(),
		"#ffffff": tcell.NewHexColor(16777215),
		"#ff0000": tcell.NewHexColor(16711680),
	}

	for k := range uu {
		c, u := k, uu[k]
		t.Run(k, func(t *testing.T) {
			assert.Equal(t, u, config.NewColor(c).Color())
		})
	}
}

func TestSkinHappy(t *testing.T) {
	s := config.NewStyles()
	require.NoError(t, s.Load("../../skins/black-and-wtf.yaml", false))
	s.Update()

	assert.Equal(t, "#ffffff", s.Body().FgColor.String())
	assert.Equal(t, "#000000", s.Body().BgColor.String())
	assert.Equal(t, "#000000", s.Table().BgColor.String())
	assert.Equal(t, tcell.ColorWhite.TrueColor(), s.FgColor())
	assert.Equal(t, tcell.ColorBlack.TrueColor(), s.BgColor())
	assert.Equal(t, tcell.ColorBlack.TrueColor(), tview.Styles.PrimitiveBackgroundColor)
}

func TestSkinColors(t *testing.T) {
	statusHighlight := func(s *config.Styles) config.Color { return s.Frame().Status.HighlightColor }
	yamlColon := func(s *config.Styles) config.Color { return s.Views().Yaml.ColonColor }
	cursorBg := func(s *config.Styles) config.Color { return s.Table().CursorBgColor }

	uu := map[string]struct {
		f   string
		get func(*config.Styles) config.Color
		e   config.Color
	}{
		"everforest-dark":  {f: "../../skins/everforest-dark.yaml", get: statusHighlight, e: "#dbbc7f"},
		"everforest-light": {f: "../../skins/everforest-light.yaml", get: statusHighlight, e: "#dfa000"},
		"rose-pine-moon":   {f: "../../skins/rose-pine-moon.yaml", get: statusHighlight, e: "#f6c177"},
		"black-and-wtf":    {f: "../../skins/black-and-wtf.yaml", get: yamlColon, e: "slategray"},
		"in-the-navy":      {f: "../../skins/in-the-navy.yaml", get: yamlColon, e: "blue"},
		"kiss":             {f: "../../skins/kiss.yaml", get: cursorBg, e: "default"},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			s := config.NewStyles()
			require.NoError(t, s.Load(u.f, false))

			assert.Equal(t, u.e, u.get(s))
		})
	}
}

func TestSkinLoad(t *testing.T) {
	uu := map[string]struct {
		f   string
		err string
	}{
		"not-exist": {
			f:   "testdata/skins/blee.yaml",
			err: "open testdata/skins/blee.yaml: no such file or directory",
		},
		"toast": {
			f: "testdata/skins/boarked.yaml",
			err: `Additional property bgColor is not allowed
Additional property fgColor is not allowed
Additional property logoColor is not allowed
Invalid type. Expected: object, given: array`,
		},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			s := config.NewStyles()
			err := s.Load(u.f, false)
			if err != nil {
				assert.Equal(t, u.err, err.Error())
			}
			assert.Equal(t, "#5f9ea0", s.Body().FgColor.String())
			assert.Equal(t, "#000000", s.Body().BgColor.String())
			assert.Equal(t, "#000000", s.Table().BgColor.String())
			assert.Equal(t, tcell.ColorCadetBlue.TrueColor(), s.FgColor())
			assert.Equal(t, tcell.ColorBlack.TrueColor(), s.BgColor())
			assert.Equal(t, tcell.ColorBlack.TrueColor(), tview.Styles.PrimitiveBackgroundColor)
		})
	}
}

func TestTabSkinLoad(t *testing.T) {
	f := filepath.Join(t.TempDir(), "skin.yaml")
	require.NoError(t, os.WriteFile(f, []byte("k9s:\n  frame:\n    tabs:\n      activeColor: red\n"), 0o600))

	s := config.NewStyles()
	require.NoError(t, s.Load(f, false))

	assert.Equal(t, config.Color("red"), s.Tab().ActiveColor)
	assert.Equal(t, config.Color("aqua"), s.Tab().BgColor)
}
