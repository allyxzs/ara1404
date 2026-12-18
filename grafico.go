package main

import (
	"fmt"
	"strings"
)

// ChartSVG renders the demo ranking as deterministic bars.
func ChartSVG() string {
	res, _ := Find(DemoSky())
	items := res.Constellations
	if len(items) > 8 {
		items = items[:8]
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 860 460" font-family="sans-serif">`)
	b.WriteString(`<rect width="860" height="460" rx="24" fill="#070b14"/>`)
	b.WriteString(`<text x="36" y="52" fill="#eef4ff" font-size="26" font-weight="bold">Constellation visibility score — demo sky (south, Dec, 22h)</text>`)
	for i, c := range items {
		y := 92 + i*44
		w := c.Score * 5.2
		fmt.Fprintf(&b, `<text x="36" y="%d" fill="#c9d6ee" font-size="17">%s</text>`, y+18, c.Name)
		fmt.Fprintf(&b, `<rect x="210" y="%d" width="%.1f" height="24" rx="12" fill="#a78bfa"/>`, y, w)
		fmt.Fprintf(&b, `<text x="%.1f" y="%d" fill="#eef4ff" font-size="16">%.1f</text>`, 222+w, y+18, c.Score)
	}
	b.WriteString(`</svg>`)
	return b.String()
}
