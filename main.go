package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

func show(s Summary, lang string) {
	title := "ARA 1288 — Commercial Projects Assistant (demo, 2026-12-17)"
	if lang == "pt" {
		title = "ARA 1288 — Assistente de Projetos Comerciais (demo, 2026-12-17)"
	} else if lang == "es" {
		title = "ARA 1288 — Asistente de Proyectos Comerciales (demo, 2026-12-17)"
	}
	fmt.Println(title)
	for _, p := range s.NextActions {
		fmt.Printf("- [%s] %-38s %s due %s priority %d -> %s\n",
			p.Bucket, p.Title, p.Kind, p.Due, p.Priority, p.Action)
	}
	fmt.Printf("%d tasks · overdue %d · today %d · week %d · later %d · done %d · open invoices %.0f (overdue %.0f)\n",
		s.Count, s.Counts["overdue"], s.Counts["today"], s.Counts["week"], s.Counts["later"],
		s.Counts["done"], s.InvoiceOpenTotal, s.InvoiceOverdueTotal)
}

func main() {
	args := os.Args[1:]
	lang := "en"
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) {
			lang = args[i+1]
		}
	}
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1288 1.0.0")
	case "demo":
		s, err := Plan(DemoInput())
		if err != nil {
			panic(err)
		}
		show(s, lang)
	case "plan", "planejar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1288 plan exemplo/tarefas.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			panic(err)
		}
		var in Input
		if err := json.Unmarshal(raw, &in); err != nil {
			panic(err)
		}
		s, err := Plan(in)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		show(s, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		s, _ := Plan(DemoInput())
		if err := os.WriteFile(out, []byte(chartSVG(s)), 0o644); err != nil {
			panic(err)
		}
		fmt.Println("wrote", out)
	case "serve":
		fmt.Println("ARA 1288 Commercial Projects Assistant at http://127.0.0.1:12880")
		panic(http.ListenAndServe("127.0.0.1:12880", handler()))
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | plan <file.json> | grafico [out.svg] | serve | --version [--lang en|pt|es]")
		os.Exit(2)
	}
}
