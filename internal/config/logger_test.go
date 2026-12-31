// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package config_test

import (
	"math"
	"testing"

	"github.com/derailed/k9s/internal/config"
	"github.com/stretchr/testify/assert"
)

func TestNewLogger(t *testing.T) {
	l := config.NewLogger()
	l = l.Validate()

	assert.Equal(t, int64(100), l.TailCount)
	assert.Equal(t, 5000, l.BufferSize)
	assert.Equal(t, 50, l.LogBufferSize)
}

func TestLoggerValidate(t *testing.T) {
	var l config.Logger
	l = l.Validate()

	assert.Equal(t, int64(100), l.TailCount)
	assert.Equal(t, 5000, l.BufferSize)
	assert.Equal(t, 50, l.LogBufferSize)
}

func TestLoggerValidateCapsLogBufferSize(t *testing.T) {
	l := config.Logger{LogBufferSize: math.MaxInt}
	l = l.Validate()

	assert.Equal(t, config.MaxLogThreshold, l.LogBufferSize)
	assert.NotPanics(t, func() { _ = make(chan string, l.LogBufferSize) })
}
