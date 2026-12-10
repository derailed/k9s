// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import (
	"math"
	"testing"

	"github.com/derailed/k9s/internal/client"
	"github.com/stretchr/testify/assert"
)

func TestHumanCPU(t *testing.T) {
	uu := map[int64]string{
		1:             "1m",
		4:             "4m",
		250:           "250m",
		999:           "999m",
		1_000:         "1",
		1_004:         "1",
		1_005:         "1.01",
		1_050:         "1.05",
		1_234:         "1.23",
		1_500:         "1.5",
		1_995:         "2",
		64_000:        "64",
		math.MaxInt64: "9223372036854775.81",
	}
	for v, e := range uu {
		assert.Equal(t, e, humanCPU(v), "millicores %d", v)
	}
}

func TestHumanMem(t *testing.T) {
	const (
		ki = int64(1024)
		mi = 1024 * ki
		gi = 1024 * mi
		ti = 1024 * gi
	)
	uu := map[int64]string{
		1:             "0Mi",
		ki:            "1Ki",
		512 * ki:      "512Ki",
		1024*ki - 513: "1023Ki",
		1024*ki - 512: "1Mi",
		mi:            "1Mi",
		200 * mi:      "200Mi",
		1_073_217_535: "1023Mi",
		1_073_293_248: "1.0Gi",
		gi - 1:        "1.0Gi",
		gi + 512*mi:   "1.5Gi",
		1023 * gi:     "1023.0Gi",
		ti - 1:        "1.0Ti",
		2*ti + 512*gi: "2.5Ti",
	}
	for v, e := range uu {
		assert.Equal(t, e, humanMem(v), "bytes %d", v)
	}
}

func TestToMcToMiHumanized(t *testing.T) {
	SetHumanizeResources(true)
	t.Cleanup(func() { SetHumanizeResources(false) })

	assert.Equal(t, ZeroValue, toMc(0))
	assert.Equal(t, "4m", toMc(4))
	assert.Equal(t, "1.5", toMc(1_500))
	assert.Equal(t, "-5", toMc(-5), "negative values are left as-is")

	assert.Equal(t, ZeroValue, toMi(0))
	assert.Equal(t, "200Mi", toMi(200*client.MegaByte))
	assert.Equal(t, "2.0Gi", toMi(2048*client.MegaByte))
}

func TestToMcToMiDefault(t *testing.T) {
	SetHumanizeResources(false)

	assert.Equal(t, "4", toMc(4))
	assert.Equal(t, "1500", toMc(1_500))
	assert.Equal(t, "200", toMi(200*client.MegaByte))
}
