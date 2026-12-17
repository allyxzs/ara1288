package main

import "fmt"

// Tasks per automation lane, deterministic byte-for-byte.
func chartSVG(s Summary) string {
	lanes := []struct{ key, label, color string }{
		{"overdue", "Overdue", "#f87171"},
		{"today", "Today", "#a3c585"},
		{"week", "This week", "#fbbf24"},
		{"later", "Later", "#7dd3fc"},
		{"done", "Done", "#5f8d6a"},
	}
	out := "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 880 460\" role=\"img\" aria-label=\"Tasks per lane\">\n"
	out += "<rect width=\"880\" height=\"460\" fill=\"#0e1a12\"/><text x=\"40\" y=\"46\" font-family=\"monospace\" font-size=\"24\" font-weight=\"700\" fill=\"#eef6ee\">ARA 1288 — Tasks per automation lane</text>\n"
	for i, l := range lanes {
		y := 86 + i*64
		n := s.Counts[l.key]
		w := float64(n) * 140
		out += fmt.Sprintf("<text x=\"40\" y=\"%d\" font-family=\"monospace\" font-size=\"16\" fill=\"#cfe3cb\">%s</text>", y+22, l.label)
		out += fmt.Sprintf("<rect x=\"220\" y=\"%d\" width=\"%.0f\" height=\"34\" rx=\"9\" fill=\"%s\"/>", y, w, l.color)
		out += fmt.Sprintf("<text x=\"%.0f\" y=\"%d\" font-family=\"monospace\" font-size=\"16\" font-weight=\"700\" fill=\"#ffffff\">%d</text>\n", 232+w, y+22, n)
	}
	return out + "</svg>\n"
}
