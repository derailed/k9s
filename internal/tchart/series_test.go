package tchart_test

import (
	"testing"
	"time"

	"github.com/derailed/k9s/internal/tchart"
	"github.com/stretchr/testify/assert"
)

func TestSeriesAdd(t *testing.T) {
	type tuple struct {
		time.Time
		float64
	}
	uu := map[string]struct {
		tt []tuple
		e  int
	}{
		"one": {
			tt: []tuple{
				{time.Now(), 1000},
			},
			e: 6,
		},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			ss := makeSeries()
			for _, tu := range u.tt {
				ss.Add(tu.Time, tu.float64)
			}
			assert.Len(t, ss, u.e)
		})
	}
}

func TestSeriesTruncate(t *testing.T) {
	uu := map[string]struct {
		n, e int
	}{
		"keeps-newest": {
			n: 2,
			e: 2,
		},
		"size-equals-len": {
			n: 5,
			e: 5,
		},
		"size-exceeds-len": {
			n: 6,
			e: 5,
		},
		"zero": {
			n: 0,
			e: 0,
		},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			ss := makeSeries()
			ss.Truncate(u.n)
			assert.Len(t, ss, u.e)
		})
	}
}

func TestSeriesTruncateKeepsNewest(t *testing.T) {
	base := time.Now()
	ss := tchart.MetricSeries{}
	for i := 0; i < 5; i++ {
		ss[base.Add(time.Duration(i)*time.Minute)] = float64(i)
	}
	ss.Truncate(2)
	kk := ss.Keys()
	if assert.Len(t, kk, 2) {
		assert.Equal(t, 3.0, ss[kk[0]])
		assert.Equal(t, 4.0, ss[kk[1]])
	}
}

// Helpers...

func makeSeries() tchart.MetricSeries {
	base := time.Now()
	return tchart.MetricSeries{
		base:                      -100,
		base.Add(time.Minute):     0,
		base.Add(2 * time.Minute): 100,
		base.Add(3 * time.Minute): 50,
		base.Add(4 * time.Minute): 10,
	}
}
