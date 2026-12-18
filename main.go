package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func printResult(res SkyResult, lang string) {
	titles := map[string]string{
		"en": "ARA 1404 — Constellation Guide (demo: southern sky, December, 22h)",
		"pt": "ARA 1404 — Guia de Constelações (demo: céu do sul, dezembro, 22h)",
		"es": "ARA 1404 — Guía de Constelaciones (demo: cielo del sur, diciembre, 22h)",
	}
	fmt.Println(titles[lang])
	for _, c := range res.Constellations {
		fmt.Printf("- %-14s star %-16s altitude %5.1f deg  score %5.1f  %s\n",
			c.Name, c.BrightStar, c.Altitude, c.Score, c.Direction)
	}
	fmt.Printf("LST %.2f h · %d well placed · best: %s\n", res.LSTHours, res.VisibleCount, res.Best)
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) && (args[i+1] == "pt" || args[i+1] == "es") {
			return args[i+1]
		}
	}
	return "en"
}

func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1404 1.0.0")
	case "demo":
		res, err := Find(DemoSky())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printResult(res, lang)
	case "find":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1404 find exemplo/sky.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req SkyRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		res, err := Find(req)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printResult(res, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | find <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
