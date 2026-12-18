package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func main() {
	args := []string{}
	raw := os.Args[1:]
	for i := 0; i < len(raw); i++ {
		if raw[i] == "--lang" {
			if i+1 >= len(raw) || (raw[i+1] != "en" && raw[i+1] != "pt" && raw[i+1] != "es") {
				fmt.Fprintln(os.Stderr, "--lang must be en, pt or es")
				os.Exit(2)
			}
			i++
			continue
		}
		args = append(args, raw[i])
	}
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: ara1832 demo | shoot <file.json> [--json] | grafico [path] | serve | --version [--lang en|pt|es]")
		os.Exit(2)
	}
	switch args[0] {
	case "--version", "version":
		fmt.Println("ara1832 1.0.0")
	case "demo":
		fmt.Print(DemoPlan().Text())
	case "shoot":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1832 shoot <file.json> [--json]")
			os.Exit(2)
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		var in Input
		if err := json.Unmarshal(data, &in); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(2)
		}
		p, err := PlanWalk(in)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(2)
		}
		asJSON := false
		for _, x := range args[2:] {
			if x == "--json" {
				asJSON = true
			}
		}
		if asJSON {
			out, _ := json.Marshal(p)
			fmt.Println(string(out))
		} else {
			fmt.Print(p.Text())
		}
	case "grafico":
		path := "assets/grafico.svg"
		if len(args) > 1 {
			path = args[1]
		}
		if err := os.WriteFile(path, []byte(Grafico(DemoPlan())), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		fmt.Println("wrote", path)
	case "serve":
		Serve()
	default:
		fmt.Fprintln(os.Stderr, "unknown command:", args[0])
		os.Exit(2)
	}
}
