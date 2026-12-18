package main

import (
	"os"
	"strings"
	"testing"
)

func TestDemoSummary(t *testing.T) {
	res, err := check(demoInput())
	if err != nil {
		t.Fatal(err)
	}
	if res.Total != 8 || res.Compliant != 5 || res.CompliancePct != 62.5 || res.DangerCount != 2 {
		t.Fatalf("unexpected summary: %+v", res)
	}
}

func TestStatuses(t *testing.T) {
	res, _ := check(demoInput())
	want := []string{"pass", "fail", "pass", "danger", "danger", "pass", "pass", "pass"}
	for i, s := range want {
		if res.Readings[i].Status != s {
			t.Errorf("reading %d (%s): got %s want %s", i, res.Readings[i].Item, res.Readings[i].Status, s)
		}
	}
}

func TestBoundaries(t *testing.T) {
	cases := []Reading{
		{"a", "cook", 74}, {"b", "hot-hold", 60}, {"c", "cold-hold", 5}, {"d", "freeze", -18},
	}
	res, err := check(Input{Readings: cases})
	if err != nil || res.Compliant != 4 {
		t.Fatalf("boundaries should pass: %+v %v", res, err)
	}
}

func TestValidation(t *testing.T) {
	for _, src := range []string{
		`{"readings":[]}`,
		`{"readings":[{"item":"x","kind":"microwave","temp_c":50}]}`,
		`{"readings":[{"item":"","kind":"cook","temp_c":80}]}`,
		`not json`,
	} {
		if _, err := runJSON([]byte(src)); err == nil {
			t.Errorf("expected error for %s", src)
		}
	}
}

func TestExampleFile(t *testing.T) {
	src, err := os.ReadFile("exemplo/temperatures.json")
	if err != nil {
		t.Fatal(err)
	}
	out, err := runJSON(src)
	if err != nil || !strings.Contains(out, `"compliance_pct": 62.5`) {
		t.Fatalf("example: %v %s", err, out)
	}
}

func TestGraficoDeterministic(t *testing.T) {
	a := graficoSVG()
	if a != graficoSVG() || !strings.Contains(a, "danger zone") || !strings.Contains(a, "<svg") {
		t.Fatal("grafico not deterministic svg")
	}
}
