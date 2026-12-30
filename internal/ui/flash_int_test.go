// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package ui

import (
	"testing"

	"github.com/derailed/k9s/internal/config"
	"github.com/derailed/k9s/internal/config/mock"
	"github.com/derailed/k9s/internal/model"
	"github.com/derailed/tcell/v2"
	"github.com/stretchr/testify/assert"
)

func TestFlashColor(t *testing.T) {
	custom := config.Flash{
		InfoColor:  "#112233",
		WarnColor:  "#445566",
		ErrorColor: "#778899",
	}

	uu := map[string]struct {
		flash *config.Flash
		level model.FlashLevel
		e     tcell.Color
	}{
		"default-info": {level: model.FlashInfo, e: tcell.ColorNavajoWhite.TrueColor()},
		"default-warn": {level: model.FlashWarn, e: tcell.ColorOrange.TrueColor()},
		"default-err":  {level: model.FlashErr, e: tcell.ColorOrangeRed.TrueColor()},
		"custom-info":  {flash: &custom, level: model.FlashInfo, e: tcell.NewHexColor(0x112233)},
		"custom-warn":  {flash: &custom, level: model.FlashWarn, e: tcell.NewHexColor(0x445566)},
		"custom-err":   {flash: &custom, level: model.FlashErr, e: tcell.NewHexColor(0x778899)},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			a := NewApp(mock.NewMockConfig(t), "test")
			if u.flash != nil {
				a.Styles.K9s.Frame.Flash = *u.flash
			}
			assert.Equal(t, u.e, NewFlash(a).flashColor(u.level))
		})
	}
}
