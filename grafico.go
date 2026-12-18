package main

import (
	"fmt"
	"strings"
)

func escXML(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;").Replace(s)
}

// Grafico renders the deterministic per-stop score chart.
func Grafico(p Plan) string {
	row := 44
	h := 90 + row*len(p.Items) + 30
	var b strings.Builder
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 760 %d\" font-family=\"sans-serif\">\n", h)
	fmt.Fprintf(&b, "<rect width=\"760\" height=\"%d\" fill=\"#0b0f17\"/>\n", h)
	fmt.Fprintf(&b, "<text x=\"28\" y=\"42\" fill=\"#f1f5f9\" font-size=\"22\" font-weight=\"bold\">ARA %d — per-stop score</text>\n", Num)
	for i, s := range p.Items {
		y := 70 + row*i
		bw := int(clamp(s.Score) * 3.6)
		name := []rune(s.Name)
		if len(name) > 28 {
			name = name[:28]
		}
		fmt.Fprintf(&b, "<text x=\"28\" y=\"%d\" fill=\"#cbd5e1\" font-size=\"14\">%s</text>\n", y+15, escXML(string(name)))
		fmt.Fprintf(&b, "<rect x=\"300\" y=\"%d\" width=\"360\" height=\"18\" rx=\"9\" fill=\"#ffffff22\"/>\n", y)
		fmt.Fprintf(&b, "<rect x=\"300\" y=\"%d\" width=\"%d\" height=\"18\" rx=\"9\" fill=\"%s\"/>\n", y, bw, Accent)
		fmt.Fprintf(&b, "<text x=\"672\" y=\"%d\" fill=\"#f1f5f9\" font-size=\"15\" font-weight=\"bold\">%.0f</text>\n", y+15, s.Score)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
