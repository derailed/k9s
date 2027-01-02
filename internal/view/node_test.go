// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNodeActionPrompt(t *testing.T) {
	for _, action := range []string{"Drain", "Cordon", "Uncordon"} {
		t.Run(action, func(t *testing.T) {
			assert.Equal(t, action+" 1 node?", nodeActionPrompt(action, 1))
			assert.Equal(t, action+" 3 nodes?", nodeActionPrompt(action, 3))
		})
	}
}
