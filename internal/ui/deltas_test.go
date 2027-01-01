// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package ui

import (
	"testing"

	"github.com/derailed/k9s/internal/render"
	"github.com/stretchr/testify/assert"
)

func TestDeltas(t *testing.T) {
	uu := []struct {
		s1, s2, e string
	}{
		{"", "", ""},
		{render.MissingValue, "", DeltaSign},
		{render.NAValue, "", ""},
		{"fred", "fred", ""},
		{"fred", "blee", DeltaSign},
		{"1", "1", ""},
		{"1", "2", PlusSign},
		{"2", "1", MinusSign},
		{"2m33s", "2m33s", ""},
		{"2m33s", "1m", MinusSign},
		{"33s", "1m", PlusSign},
		{"10Gi", "10Gi", ""},
		{"10Gi", "20Gi", PlusSign},
		{"30Gi", "20Gi", MinusSign},
		{"15%", "15%", ""},
		{"20%", "40%", PlusSign},
		{"5%", "2%", MinusSign},
		// Humanized CPU/MEM values.
		{"250m", "500m", PlusSign},
		{"1", "1.5", PlusSign},
		{"1", "999m", MinusSign},
		{"2", "2", ""},
		{"512Mi", "1.0Gi", PlusSign},
		{"1.2Gi", "900Mi", MinusSign},
		{"1", "fred", MinusSign},
	}

	for _, u := range uu {
		assert.Equal(t, u.e, Deltas(u.s1, u.s2))
	}
}
