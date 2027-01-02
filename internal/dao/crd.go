// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao

var (
	_ Accessor = (*CustomResourceDefinition)(nil)
	_ Nuker    = (*CustomResourceDefinition)(nil)
)

// CustomResourceDefinition represents a CRD resource model.
type CustomResourceDefinition struct {
	Resource
}

// ToYAML returns a resource yaml.
func (c *CustomResourceDefinition) ToYAML(path string, showManaged bool) (string, error) {
	// The informer cache has no schemas, ask the api server for them.
	return c.Generic.ToYAML(path, showManaged)
}
