package main

import (
	"encoding/json"
	"fmt"
	"math"
)

// Food-safety temperature log: reference rules per reading kind.
// These are common reference values only; they do not replace official
// regulations or professional guidance (see README limits).

type Reading struct {
	Item  string  `json:"item"`
	Kind  string  `json:"kind"`
	TempC float64 `json:"temp_c"`
}

type Input struct {
	Readings []Reading `json:"readings"`
}

type ReadingResult struct {
	Item   string  `json:"item"`
	Kind   string  `json:"kind"`
	TempC  float64 `json:"temp_c"`
	Rule   string  `json:"rule"`
	Status string  `json:"status"`
	Action string  `json:"action"`
}

type Result struct {
	Total         int             `json:"total"`
	Compliant     int             `json:"compliant"`
	CompliancePct float64         `json:"compliance_pct"`
	DangerCount   int             `json:"danger_count"`
	Readings      []ReadingResult `json:"readings"`
}

type rule struct {
	text    string
	pass    func(float64) bool
	okAct   string
	failAct string
	danger  bool // failing means the food sits in the 5-60 C danger zone
}

var rules = map[string]rule{
	"cook":      {">= 74 C", func(t float64) bool { return t >= 74 }, "log and serve", "keep cooking until the rule is met, then re-measure", false},
	"reheat":    {">= 74 C", func(t float64) bool { return t >= 74 }, "log and serve", "keep reheating until the rule is met, then re-measure", false},
	"hot-hold":  {">= 60 C", func(t float64) bool { return t >= 60 }, "log and keep hot", "reheat rapidly to >= 74 C or discard per your local rules", true},
	"cold-hold": {"<= 5 C", func(t float64) bool { return t <= 5 }, "log and keep chilled", "chill rapidly, check time in the danger zone, discard if unsure", true},
	"freeze":    {"<= -18 C", func(t float64) bool { return t <= -18 }, "log and keep frozen", "check the freezer, move food to a working unit, discard if thawed and unsure", false},
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }

func demoInput() Input {
	return Input{Readings: []Reading{
		{"Chicken breast", "cook", 76},
		{"Ground beef", "cook", 68},
		{"Cold salad", "cold-hold", 3.5},
		{"Soup bain-marie", "hot-hold", 57},
		{"Milk jug", "cold-hold", 8},
		{"Reheated stew", "reheat", 78},
		{"Ice cream", "freeze", -20},
		{"Steamed rice", "hot-hold", 65},
	}}
}

func check(in Input) (Result, error) {
	if len(in.Readings) == 0 {
		return Result{}, fmt.Errorf("readings must be a non-empty array")
	}
	res := Result{Total: len(in.Readings)}
	for _, rd := range in.Readings {
		if rd.Item == "" {
			return Result{}, fmt.Errorf("reading missing item")
		}
		rl, ok := rules[rd.Kind]
		if !ok {
			return Result{}, fmt.Errorf("unknown kind %q (use cook, reheat, hot-hold, cold-hold, freeze)", rd.Kind)
		}
		if rd.TempC < -60 || rd.TempC > 300 {
			return Result{}, fmt.Errorf("%s temp_c out of plausible range", rd.Item)
		}
		rr := ReadingResult{Item: rd.Item, Kind: rd.Kind, TempC: rd.TempC, Rule: rl.text}
		switch {
		case rl.pass(rd.TempC):
			rr.Status, rr.Action = "pass", rl.okAct
			res.Compliant++
		case rl.danger:
			rr.Status, rr.Action = "danger", rl.failAct
			res.DangerCount++
		default:
			rr.Status, rr.Action = "fail", rl.failAct
		}
		res.Readings = append(res.Readings, rr)
	}
	res.CompliancePct = round1(float64(res.Compliant) / float64(res.Total) * 100)
	return res, nil
}

func runJSON(src []byte) (string, error) {
	var in Input
	if err := json.Unmarshal(src, &in); err != nil {
		return "", fmt.Errorf("invalid JSON: %w", err)
	}
	res, err := check(in)
	if err != nil {
		return "", err
	}
	out, err := json.MarshalIndent(res, "", "  ")
	return string(out), err
}

func demoJSON() (string, error) {
	res, err := check(demoInput())
	if err != nil {
		return "", err
	}
	out, err := json.MarshalIndent(res, "", "  ")
	return string(out), err
}
