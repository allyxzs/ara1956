package main

import (
	"fmt"
	"os"
)

func main() {
	var args []string
	raw := os.Args[1:]
	for i := 0; i < len(raw); i++ {
		if raw[i] == "--lang" {
			if i+1 >= len(raw) || (raw[i+1] != "en" && raw[i+1] != "pt" && raw[i+1] != "es") {
				fmt.Fprintln(os.Stderr, "error: --lang must be en|pt|es")
				os.Exit(2)
			}
			i++
			continue
		}
		args = append(args, raw[i])
	}
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	var err error
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1956 1.0.0")
	case "demo":
		var out string
		out, err = demoJSON()
		fmt.Println(out)
	case "temperatures":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1956 temperatures <file.json>")
			os.Exit(2)
		}
		var src []byte
		src, err = os.ReadFile(args[1])
		if err == nil {
			var out string
			out, err = runJSON(src)
			fmt.Println(out)
		}
	case "grafico":
		path := "assets/grafico.svg"
		if len(args) > 1 {
			path = args[1]
		}
		err = os.WriteFile(path, []byte(graficoSVG()), 0o644)
		if err == nil {
			fmt.Println(path)
		}
	case "serve":
		err = serve()
	default:
		fmt.Fprintln(os.Stderr, "usage: ara1956 demo|temperatures <file.json>|grafico [path]|serve|--version [--lang en|pt|es]")
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
