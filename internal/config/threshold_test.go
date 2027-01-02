// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package config_test

import (
	"testing"

	"github.com/derailed/k9s/internal/config"
	"github.com/stretchr/testify/assert"
)

func TestSeverityValidate(t *testing.T) {
	uu := map[string]struct {
		d, e *config.Severity
	}{
		"default": {
			d: config.NewSeverity(),
			e: config.NewSeverity(),
		},
		"toast": {
			d: &config.Severity{Warn: 10},
			e: &config.Severity{Warn: 10, Critical: 90},
		},
		"negative": {
			d: &config.Severity{Warn: -1},
			e: config.NewSeverity(),
		},
		"out-of-range": {
			d: &config.Severity{Warn: 150},
			e: config.NewSeverity(),
		},
		"critical-only-above-default-warn": {
			d: &config.Severity{Critical: 80},
			e: &config.Severity{Warn: 70, Critical: 80},
		},
		"critical-only-below-default-warn": {
			d: &config.Severity{Critical: 50},
			e: &config.Severity{Warn: 38, Critical: 50},
		},
		"critical-only-at-default-warn": {
			d: &config.Severity{Critical: 70},
			e: &config.Severity{Warn: 54, Critical: 70},
		},
		"critical-only-lowest": {
			d: &config.Severity{Critical: 1},
			e: &config.Severity{Warn: 1, Critical: 1},
		},
		"warn-only-above-default-critical": {
			d: &config.Severity{Warn: 95},
			e: &config.Severity{Warn: 70, Critical: 90},
		},
		"inverted": {
			d: &config.Severity{Warn: 90, Critical: 50},
			e: &config.Severity{Warn: 38, Critical: 50},
		},
		"inverted-by-written-default-warn": {
			d: &config.Severity{Warn: 70, Critical: 50},
			e: &config.Severity{Warn: 38, Critical: 50},
		},
		"equal": {
			d: &config.Severity{Warn: 80, Critical: 80},
			e: &config.Severity{Warn: 62, Critical: 80},
		},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			u.d.Validate()
			assert.Equal(t, u.e, u.d)
		})
	}
}

func TestLevelFor(t *testing.T) {
	uu := map[string]struct {
		k string
		v int
		e config.SeverityLevel
	}{
		"normal": {
			k: config.CPU,
			v: 0,
			e: config.SeverityLow,
		},
		"4": {
			k: config.CPU,
			v: 71,
			e: config.SeverityMedium,
		},
		"3": {
			k: config.CPU,
			v: 75,
			e: config.SeverityMedium,
		},
		"2": {
			k: config.CPU,
			v: 80,
			e: config.SeverityMedium,
		},
		"1": {
			k: config.CPU,
			v: 100,
			e: config.SeverityHigh,
		},
		"over": {
			k: config.CPU,
			v: 150,
			e: config.SeverityLow,
		},
		"over-mem": {
			k: config.MEM,
			v: 150,
			e: config.SeverityLow,
		},
	}

	o := config.NewThreshold()
	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			assert.Equal(t, u.e, o.LevelFor(u.k, u.v))
		})
	}
}
