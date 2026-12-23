package fareio

import (
	_ "embed"
)

//go:embed data/specific-fares-2028.json
var specificFares2028JSON []byte

//go:embed data/adjusted-fares-2028.json
var adjustedFares2028JSON []byte

// New2028Registry は2028年版の特定運賃と調整運賃を読み込みます。
func New2028Registry() (*Registry, error) {
	return newRegistry(specificFares2028JSON, adjustedFares2028JSON)
}
