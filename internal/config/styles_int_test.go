// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_newStyle(t *testing.T) {
	s := newStyle()

	assert.Equal(t, Color("black"), s.Body.BgColor)
	assert.Equal(t, Color("cadetblue"), s.Body.FgColor)
	assert.Equal(t, Color("lightskyblue"), s.Frame.Status.NewColor)
}

func TestStockSkinLogLevelColors(t *testing.T) {
	want := newLog()
	assert.NotEmpty(t, want.ErrorColor)
	assert.NotEmpty(t, want.WarnColor)
	assert.NotEmpty(t, want.DebugColor)

	stock := NewStyles().Views().Log
	assert.Equal(t, want.ErrorColor, stock.ErrorColor)
	assert.Equal(t, want.WarnColor, stock.WarnColor)
	assert.Equal(t, want.DebugColor, stock.DebugColor)

	// A custom skin without log level colors keeps the stock ones.
	s := NewStyles()
	s.Reset(false)
	assert.NoError(t, s.Load("testdata/skins/black-and-wtf.yaml", false))
	assert.Equal(t, want.ErrorColor, s.Views().Log.ErrorColor)
	assert.Equal(t, want.WarnColor, s.Views().Log.WarnColor)
	assert.Equal(t, want.DebugColor, s.Views().Log.DebugColor)
}
