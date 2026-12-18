package main

import ("fmt"; "strings")

// GraficoSVG renders the demo breakdown as a deterministic bar chart.
func GraficoSVG() string {
	r, _ := Analyze(DemoInput())
	max := 1.0
	for _, row := range r.Rows { if row.Value > max { max = row.Value } }
	var b strings.Builder
	h := 90 + len(r.Rows)*34
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 760 %d"><rect width="760" height="%d" fill="#0a0e14"/>`, h, h)
	fmt.Fprintf(&b, `<text x="28" y="42" font-family="sans-serif" font-size="24" font-weight="bold" fill="#e8eef6">ARA 1736 · Softball Lineup Planner</text>`)
	for i, row := range r.Rows {
		y := 70 + i*34; w := int(row.Value / max * 380)
		fmt.Fprintf(&b, `<text x="28" y="%d" font-family="sans-serif" font-size="15" fill="#a9b8ca">%s</text>`, y+16, row.Label)
		fmt.Fprintf(&b, `<rect x="300" y="%d" width="%d" height="20" rx="7" fill="#fb923c"/>`, y, w)
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="sans-serif" font-size="15" fill="#e8eef6">%.1f</text>`, 308+w, y+16, row.Value)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
