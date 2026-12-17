package main

// Core of ARA 1288 Commercial Projects Assistant: automation lanes for
// milestones, invoices, follow-ups and reports.

import (
	"fmt"
	"sort"
	"time"
)

type Task struct {
	Title   string  `json:"title"`
	Project string  `json:"project"`
	Kind    string  `json:"kind"` // milestone|invoice|followup|report
	Due     string  `json:"due"`  // YYYY-MM-DD
	Amount  float64 `json:"amount,omitempty"`
	Done    bool    `json:"done,omitempty"`
}

type Input struct {
	Reference string `json:"reference"` // YYYY-MM-DD, defaults to demo date
	Tasks     []Task `json:"tasks"`
}

type Planned struct {
	Task
	Days     int    `json:"days"`
	Bucket   string `json:"bucket"` // overdue|today|week|later|done
	Priority int    `json:"priority"`
	Action   string `json:"action"`
}

type Summary struct {
	Agent               string         `json:"agent"`
	Reference           string         `json:"reference"`
	Count               int            `json:"count"`
	Counts              map[string]int `json:"counts"`
	InvoiceOpenTotal    float64        `json:"invoice_open_total"`
	InvoiceOverdueTotal float64        `json:"invoice_overdue_total"`
	Tasks               []Planned      `json:"tasks"`
	NextActions         []Planned      `json:"next_actions"`
}

var kinds = map[string]bool{"milestone": true, "invoice": true, "followup": true, "report": true}

func actionFor(kind string) string {
	switch kind {
	case "invoice":
		return "send_invoice_reminder"
	case "milestone":
		return "confirm_milestone"
	case "followup":
		return "follow_up_client"
	case "report":
		return "prepare_report"
	}
	return "none"
}

func bucketFor(days int, done bool) string {
	switch {
	case done:
		return "done"
	case days < 0:
		return "overdue"
	case days == 0:
		return "today"
	case days <= 7:
		return "week"
	default:
		return "later"
	}
}

func priorityFor(days int, kind string, done bool) int {
	if done {
		return 0
	}
	base := 0
	switch {
	case days < 0:
		base = 100 + min(-days, 30)
	case days == 0:
		base = 90
	case days <= 7:
		base = 70 - days
	default:
		base = max(10, 40-days)
	}
	if kind == "invoice" {
		base += 8
	} else if kind == "milestone" {
		base += 5
	}
	return base
}

func Plan(in Input) (Summary, error) {
	if len(in.Tasks) == 0 {
		return Summary{}, fmt.Errorf("no tasks")
	}
	ref := in.Reference
	if ref == "" {
		ref = "2026-12-17"
	}
	refDate, err := time.Parse("2006-01-02", ref)
	if err != nil {
		return Summary{}, fmt.Errorf("invalid reference date %q", ref)
	}
	s := Summary{Agent: "ara1288", Reference: ref, Counts: map[string]int{
		"overdue": 0, "today": 0, "week": 0, "later": 0, "done": 0}}
	for _, tk := range in.Tasks {
		if tk.Title == "" {
			return Summary{}, fmt.Errorf("task without title")
		}
		if !kinds[tk.Kind] {
			return Summary{}, fmt.Errorf("invalid kind %q in %s", tk.Kind, tk.Title)
		}
		if tk.Amount < 0 {
			return Summary{}, fmt.Errorf("negative amount in %s", tk.Title)
		}
		due, err := time.Parse("2006-01-02", tk.Due)
		if err != nil {
			return Summary{}, fmt.Errorf("invalid due date %q in %s", tk.Due, tk.Title)
		}
		days := int(due.Sub(refDate).Hours() / 24)
		p := Planned{Task: tk, Days: days, Bucket: bucketFor(days, tk.Done),
			Priority: priorityFor(days, tk.Kind, tk.Done), Action: actionFor(tk.Kind)}
		if tk.Done {
			p.Action = "none"
		}
		s.Counts[p.Bucket]++
		if tk.Kind == "invoice" && !tk.Done {
			s.InvoiceOpenTotal += tk.Amount
			if days < 0 {
				s.InvoiceOverdueTotal += tk.Amount
			}
		}
		s.Tasks = append(s.Tasks, p)
	}
	sort.SliceStable(s.Tasks, func(i, j int) bool { return s.Tasks[i].Priority > s.Tasks[j].Priority })
	s.Count = len(s.Tasks)
	for _, p := range s.Tasks {
		if !p.Done {
			s.NextActions = append(s.NextActions, p)
		}
	}
	return s, nil
}

func DemoInput() Input {
	return Input{Reference: "2026-12-17", Tasks: []Task{
		{Title: "Invoice #1042 — Aurora", Project: "Aurora Storefront", Kind: "invoice", Due: "2026-12-14", Amount: 18000},
		{Title: "Milestone: Beta go-live", Project: "Beta Logistics Hub", Kind: "milestone", Due: "2026-12-16"},
		{Title: "Follow up Cedar brand approval", Project: "Cedar Rebrand", Kind: "followup", Due: "2026-12-17"},
		{Title: "Invoice #1043 — Delta", Project: "Delta Checkout", Kind: "invoice", Due: "2026-12-19", Amount: 13500},
		{Title: "Weekly report — Echo", Project: "Echo Loyalty App", Kind: "report", Due: "2026-12-21"},
		{Title: "Milestone: Aurora phase 2 kickoff", Project: "Aurora Storefront", Kind: "milestone", Due: "2026-12-28"},
		{Title: "Invoice #1039 — Cedar (paid)", Project: "Cedar Rebrand", Kind: "invoice", Due: "2026-12-10", Amount: 9000, Done: true},
	}}
}
