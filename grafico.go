package main

import (
	"fmt"
	"strings"
)

// Deterministic SVG: one thermometer bar per demo reading, danger band shaded.
func graficoSVG() string {
	res, _ := check(demoInput())
	h := 110 + len(res.Readings)*46
	var b strings.Builder
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 760 %d\" font-family=\"sans-serif\">\n", h)
	fmt.Fprintf(&b, "<rect width=\"760\" height=\"%d\" fill=\"#0b0f17\"/>\n", h)
	b.WriteString("<text x=\"36\" y=\"44\" font-size=\"24\" font-weight=\"bold\" fill=\"#e8edf5\">ara1956 · Food Safety Temperature Log</text>\n")
	// scale: -30..100 C maps to x 36..660; danger band 5..60 C
	x := func(t float64) float64 { return 36 + (t+30)/130*624 }
	fmt.Fprintf(&b, "<rect x=\"%.1f\" y=\"64\" width=\"%.1f\" height=\"%d\" fill=\"#ef4444\" opacity=\"0.16\"/>\n",
		x(5), x(60)-x(5), h-96)
	fmt.Fprintf(&b, "<text x=\"%.1f\" y=\"84\" font-size=\"13\" fill=\"#f87171\">danger zone 5-60 C</text>\n", x(5)+8)
	colors := map[string]string{"pass": "#4ade80", "fail": "#fb923c", "danger": "#ef4444"}
	for i, r := range res.Readings {
		y := 104 + i*46
		fmt.Fprintf(&b, "<text x=\"36\" y=\"%d\" font-size=\"14\" fill=\"#9fb0c7\">%s (%s)</text>\n", y, r.Item, r.Kind)
		fmt.Fprintf(&b, "<rect x=\"36\" y=\"%d\" width=\"%.1f\" height=\"16\" rx=\"8\" fill=\"%s\"/>\n",
			y+7, x(r.TempC)-36, colors[r.Status])
		fmt.Fprintf(&b, "<text x=\"%.1f\" y=\"%d\" font-size=\"14\" font-weight=\"bold\" fill=\"#e8edf5\">%g C · %s</text>\n",
			x(r.TempC)+10, y+20, r.TempC, r.Status)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
