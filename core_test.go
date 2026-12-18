package main

import (
	"os"
	"strings"
	"testing"
)

func TestDemoDeterministic(t *testing.T) {
	if DemoPlan().Text() != DemoPlan().Text() {
		t.Fatal("demo not deterministic")
	}
	if len(DemoPlan().Items) != 5 {
		t.Fatal("expected 5 spots")
	}
}
func TestGoldenWindowSummary(t *testing.T) {
	p := DemoPlan()
	if p.Summary[0].Value != "18:12–19:32" {
		t.Fatalf("golden window = %s", p.Summary[0].Value)
	}
}
func TestCrowdAndTripodFlags(t *testing.T) {
	p := DemoPlan()
	found := map[string]bool{}
	for _, al := range p.Alerts {
		found[al.Code] = true
	}
	if !found["crowded"] || !found["no_tripod"] {
		t.Fatalf("expected crowded+no_tripod, got %v", p.Alerts)
	}
}
func TestMissedLight(t *testing.T) {
	p, err := PlanWalk(Input{Start: "15:00", Sunset: "19:12", MaxCrowd: 70, Items: []Item{
		{Name: "Early", TravelMin: 5, StayMin: 10, IdealOffsetMin: -10, Light: 90, Crowd: 10, Tripod: true}}})
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Alerts) == 0 || p.Alerts[0].Code != "missed_light" {
		t.Fatalf("expected missed_light, got %v", p.Alerts)
	}
}
func TestEmptyRejected(t *testing.T) {
	if _, err := PlanWalk(Input{Start: "17:00"}); err == nil {
		t.Fatal("expected error")
	}
}
func TestGraficoDeterministic(t *testing.T) {
	g := Grafico(DemoPlan())
	if g != Grafico(DemoPlan()) || !strings.HasPrefix(g, "<svg") || !strings.Contains(g, "#fbbf24") {
		t.Fatal("grafico not deterministic svg")
	}
}
func TestTrilingualKeys(t *testing.T) {
	en := Dicionarios["en"]
	for _, lg := range []string{"pt", "es"} {
		if len(Dicionarios[lg]) != len(en) {
			t.Fatalf("%s key count differs", lg)
		}
		for k := range en {
			if _, ok := Dicionarios[lg][k]; !ok {
				t.Fatalf("%s missing %s", lg, k)
			}
		}
	}
	page := Page()
	for _, needle := range []string{"localStorage", `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`} {
		if !strings.Contains(page, needle) {
			t.Fatalf("page missing %s", needle)
		}
	}
}
func TestReadmesLink(t *testing.T) {
	links := map[string][]string{
		"README.md":       {"README.pt-BR.md", "README.es.md"},
		"README.pt-BR.md": {"README.md", "README.es.md"},
		"README.es.md":    {"README.md", "README.pt-BR.md"},
	}
	for f, others := range links {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, o := range others {
			if !strings.Contains(string(data), "("+o+")") {
				t.Fatalf("%s does not link %s", f, o)
			}
		}
	}
}
