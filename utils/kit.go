package utils

import (
	_ "embed"
	"encoding/json"

	"charm.land/glamour/v2/ansi"
	"charm.land/glamour/v2/styles"
)

// KitStyle is the name of the kit's style: the colours of Viswa's terminal
// kit (Rex), on a #121416 background with #292c31 panels.
const KitStyle = "kit"

//go:embed kit/kit.json
var kitStyleJSON []byte

func init() {
	var cfg ansi.StyleConfig
	if err := json.Unmarshal(kitStyleJSON, &cfg); err != nil {
		panic("glow: bad kit style: " + err.Error())
	}
	styles.DefaultStyles[KitStyle] = &cfg
}
