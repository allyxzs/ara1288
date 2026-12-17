package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestDemoQueue(t *testing.T) {
	s, err := Plan(DemoInput())
	if err != nil {
		t.Fatal(err)
	}
	if s.Count != 7 || s.Counts["overdue"] != 2 || s.Counts["today"] != 1 ||
		s.Counts["week"] != 2 || s.Counts["later"] != 1 || s.Counts["done"] != 1 {
		t.Fatalf("counts %+v", s.Counts)
	}
	if s.InvoiceOpenTotal != 31500 || s.InvoiceOverdueTotal != 18000 {
		t.Fatalf("invoices %.0f %.0f", s.InvoiceOpenTotal, s.InvoiceOverdueTotal)
	}
	if s.NextActions[0].Action != "send_invoice_reminder" {
		t.Fatalf("first action %s", s.NextActions[0].Action)
	}
}

func TestBucketsAndPriority(t *testing.T) {
	if bucketFor(-1, false) != "overdue" || bucketFor(0, false) != "today" ||
		bucketFor(7, false) != "week" || bucketFor(8, false) != "later" || bucketFor(-5, true) != "done" {
		t.Fatal("buckets")
	}
	if priorityFor(-3, "invoice", false) <= priorityFor(0, "invoice", false) {
		t.Fatal("overdue must outrank today")
	}
	if priorityFor(-3, "invoice", true) != 0 {
		t.Fatal("done priority")
	}
}

func TestErrors(t *testing.T) {
	if _, err := Plan(Input{}); err == nil {
		t.Fatal("empty")
	}
	bad := DemoInput()
	bad.Tasks[0].Kind = "email"
	if _, err := Plan(bad); err == nil {
		t.Fatal("kind")
	}
	bad = DemoInput()
	bad.Tasks[0].Due = "14/12/2026"
	if _, err := Plan(bad); err == nil {
		t.Fatal("date")
	}
}

func TestExampleFile(t *testing.T) {
	raw, err := os.ReadFile("exemplo/tarefas.json")
	if err != nil {
		t.Fatal(err)
	}
	var in Input
	if err := json.Unmarshal(raw, &in); err != nil {
		t.Fatal(err)
	}
	s, err := Plan(in)
	if err != nil || s.Count != 7 {
		t.Fatalf("%v %d", err, s.Count)
	}
}

func TestChartDeterministic(t *testing.T) {
	s, _ := Plan(DemoInput())
	if chartSVG(s) != chartSVG(s) || !strings.Contains(chartSVG(s), "Overdue") {
		t.Fatal("chart")
	}
}

func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{`"en":{`, `"pt":{`, `"es":{`, "localStorage", "ara1288-lang",
		`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, `||"en"`} {
		if !strings.Contains(paginaHTML, needle) {
			t.Fatalf("missing %s", needle)
		}
	}
	for _, key := range []string{"title", "subtitle", "lanes", "analyze", "limits", "overdue", "send_invoice_reminder"} {
		if n := strings.Count(paginaHTML, `"`+key+`":"`); n != 3 {
			t.Fatalf("key %s count %d", key, n)
		}
	}
}

func TestReadmesTrilingual(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, link := range []string{"README.pt-BR.md", "README.es.md", "assets/demo.gif", "127.0.0.1:12880"} {
			if !strings.Contains(string(raw), link) {
				t.Fatalf("%s missing %s", f, link)
			}
		}
	}
}
