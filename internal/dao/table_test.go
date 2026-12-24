// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

func TestDecodeTable(t *testing.T) {
	uu := map[string]struct {
		row        metav1.TableRow
		namespaced bool
		e          []any
	}{
		"raw": {
			row: metav1.TableRow{
				Cells:  []any{"fred", int64(1)},
				Object: runtime.RawExtension{Raw: []byte(`{"apiVersion":"v1","kind":"Pod","metadata":{"name":"fred","namespace":"ns1"}}`)},
			},
			namespaced: true,
			e:          []any{"ns1", "fred", int64(1)},
		},
		"no-object": {
			row:        metav1.TableRow{Cells: []any{"fred", int64(1)}},
			namespaced: true,
			e:          []any{"", "fred", int64(1)},
		},
		"cluster-scoped": {
			row: metav1.TableRow{Cells: []any{"fred", int64(1)}},
			e:   []any{"fred", int64(1)},
		},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			ta := metav1.Table{
				ColumnDefinitions: []metav1.TableColumnDefinition{
					{Name: "Name", Type: "string"},
					{Name: "Restarts", Type: "integer"},
				},
				Rows: []metav1.TableRow{u.row},
			}
			o, err := decodeTable(context.Background(), &ta, u.namespaced)
			require.NoError(t, err)

			tt, ok := o.(*metav1.Table)
			require.True(t, ok)
			assert.Len(t, tt.Rows[0].Cells, len(tt.ColumnDefinitions))
			assert.Equal(t, u.e, tt.Rows[0].Cells)
		})
	}
}
