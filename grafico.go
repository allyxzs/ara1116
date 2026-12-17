package main

import (
	"fmt"
	"strings"
)

// graficoSVG is deterministic: demo pack reading seconds per card.
func graficoSVG() string {
	pack, err := buildPack(demoInput)
	if err != nil {
		panic(err)
	}
	max := 1
	type row struct {
		code string
		secs int
	}
	var rows []row
	for _, code := range pack.Included {
		card, _ := cardByCode(code)
		secs := card.readingSeconds(demoInput.Level)
		if secs > max {
			max = secs
		}
		rows = append(rows, row{code, secs})
	}
	rowH := 52
	h := 90 + len(rows)*rowH
	var b strings.Builder
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 920 %d\" font-family=\"sans-serif\">\n", h)
	fmt.Fprintf(&b, "<rect width=\"920\" height=\"%d\" fill=\"#0a0e2a\"/>\n", h)
	b.WriteString("<text x=\"24\" y=\"40\" fill=\"#eef2ff\" font-size=\"22\" font-weight=\"bold\">ARA 1116 · Demo guide pack — reading seconds per card</text>\n")
	for i, r := range rows {
		y := 66 + i*rowH
		w := r.secs * 520 / max
		color := "#c4b5fd"
		if i%2 == 1 {
			color = "#60a5fa"
		}
		fmt.Fprintf(&b, "<text x=\"24\" y=\"%d\" fill=\"#eef2ff\" font-size=\"16\">%s</text>\n", y+22, r.code)
		fmt.Fprintf(&b, "<rect x=\"210\" y=\"%d\" width=\"%d\" height=\"28\" rx=\"9\" fill=\"%s\"/>\n", y, w, color)
		fmt.Fprintf(&b, "<text x=\"%d\" y=\"%d\" fill=\"#aab4dd\" font-size=\"15\">~%ds</text>\n", 222+w, y+22, r.secs)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
