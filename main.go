package main

import (
	"fmt"
	"os"
)

const version = "1.0.0"

func printPack(pack Pack, title string) {
	s := pack.Summary
	fmt.Println(title)
	fmt.Printf("Cards included: %v · saved for later: %v · reading ~%v min · level %v\n",
		s["cardsIncluded"], s["deferred"], s["readingMinutes"], s["level"])
	for _, item := range pack.Items {
		fmt.Printf("  - %s %s (%s)\n", item.Code, item.Value, item.Note)
	}
	fmt.Println("Plain-language guidance only — not therapy, diagnosis or crisis care.")
	fmt.Println(crisisGuidance)
}

func main() {
	cmd := "demo"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1116 " + version)
	case "demo":
		pack, err := buildPack(demoInput)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		printPack(pack, "ARA 1116 Mental Health Guide — demo (fictional pack) ("+demoDate+")")
	case "guide":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: ara1116 guide <topicos.json>")
			os.Exit(2)
		}
		data, err := os.ReadFile(os.Args[2])
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		in, err := parseGuideInput(data)
		if err == nil {
			var pack Pack
			pack, err = buildPack(in)
			if err == nil {
				printPack(pack, "ARA 1116 Mental Health Guide — your pack")
				return
			}
		}
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	case "grafico":
		path := "assets/grafico.svg"
		if len(os.Args) > 2 {
			path = os.Args[2]
		}
		if err := os.WriteFile(path, []byte(graficoSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		fmt.Println(path)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "usage: ara1116 [demo|guide <file>|grafico <path>|serve|--version]")
		os.Exit(2)
	}
}
