package main

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
)

const (
	Agent  = "ara1832"
	Num    = 1832
	Name   = "Photography Walk Planner"
	Port   = 18320
	Accent = "#fbbf24"
	Date   = "2026-12-18"
)

const demoJSON = `{"start": "17:40", "sunset": "19:12", "maxCrowd": 70, "items": [{"name": "Old Town Alley", "travelMin": 8, "stayMin": 15, "idealOffsetMin": -75, "light": 72, "crowd": 35, "tripod": true}, {"name": "Cathedral Steps", "travelMin": 10, "stayMin": 20, "idealOffsetMin": -45, "light": 85, "crowd": 80, "tripod": false}, {"name": "River Bend Rail", "travelMin": 12, "stayMin": 20, "idealOffsetMin": -15, "light": 95, "crowd": 55, "tripod": true}, {"name": "Harbor Cranes", "travelMin": 9, "stayMin": 15, "idealOffsetMin": 5, "light": 90, "crowd": 30, "tripod": true}, {"name": "Lighthouse Point", "travelMin": 14, "stayMin": 25, "idealOffsetMin": 25, "light": 78, "crowd": 20, "tripod": true}]}`

type Item struct {
	Name           string  `json:"name"`
	TravelMin      float64 `json:"travelMin"`
	StayMin        float64 `json:"stayMin"`
	IdealOffsetMin float64 `json:"idealOffsetMin"`
	Light          float64 `json:"light"`
	Crowd          float64 `json:"crowd"`
	Tripod         bool    `json:"tripod"`
}
type Input struct {
	Start    string  `json:"start"`
	Sunset   string  `json:"sunset"`
	MaxCrowd float64 `json:"maxCrowd"`
	Items    []Item  `json:"items"`
}
type Stop struct {
	Name   string  `json:"name"`
	Arrive string  `json:"arrive"`
	Depart string  `json:"depart"`
	Score  float64 `json:"score"`
	Note   string  `json:"note"`
}
type Alert struct {
	Code string `json:"code"`
	Item string `json:"item"`
}
type Summary struct {
	K     string `json:"k"`
	Value string `json:"value"`
}
type Plan struct {
	Agent           string    `json:"agent"`
	Start           string    `json:"start"`
	Finish          string    `json:"finish"`
	TotalMin        float64   `json:"totalMin"`
	Score           float64   `json:"score"`
	Summary         []Summary `json:"summary"`
	Items           []Stop    `json:"items"`
	Alerts          []Alert   `json:"alerts"`
	Recommendations []string  `json:"recommendations"`
}

func clock(s string) float64 {
	var h, m float64
	fmt.Sscanf(s, "%f:%f", &h, &m)
	return h*60 + m
}
func fmtClock(mins float64) string {
	m := ((int(math.Round(mins)) % 1440) + 1440) % 1440
	return fmt.Sprintf("%02d:%02d", m/60, m%60)
}
func clamp(x float64) float64 { return math.Max(0, math.Min(100, x)) }
func round1(x float64) float64 { return math.Round(x*10) / 10 }

// PlanWalk times each spot against its ideal offset from sunset: light
// quality minus deviation and crowd penalties, tripod bans flagged.
func PlanWalk(in Input) (Plan, error) {
	if len(in.Items) == 0 {
		return Plan{}, fmt.Errorf("items must not be empty")
	}
	start, sunset := clock(in.Start), clock(in.Sunset)
	t := start
	stops := []Stop{}
	alerts := []Alert{}
	lightSum, scoreSum := 0.0, 0.0
	missed, noTripod := false, false
	for _, it := range in.Items {
		arrive := t + it.TravelMin
		ideal := sunset + it.IdealOffsetMin
		dev := math.Abs(arrive - ideal)
		if dev > 35 {
			alerts = append(alerts, Alert{"missed_light", it.Name})
			missed = true
		}
		if it.Crowd > in.MaxCrowd {
			alerts = append(alerts, Alert{"crowded", it.Name})
		}
		if !it.Tripod {
			alerts = append(alerts, Alert{"no_tripod", it.Name})
			noTripod = true
		}
		if arrive > sunset+45 {
			alerts = append(alerts, Alert{"after_dark", it.Name})
		}
		score := clamp(it.Light - dev*0.6 - math.Max(0, it.Crowd-in.MaxCrowd)*0.3)
		lightSum += it.Light
		scoreSum += score
		depart := arrive + it.StayMin
		stops = append(stops, Stop{it.Name, fmtClock(arrive), fmtClock(depart), round1(score),
			fmt.Sprintf("ideal %s · light %.0f · crowd %.0f", fmtClock(ideal), it.Light, it.Crowd)})
		t = depart
	}
	recs := []string{}
	if missed {
		recs = append(recs, "leave_earlier", "swap_order")
	}
	if noTripod {
		recs = append(recs, "travel_light")
	}
	recs = append(recs, "stay_blue_hour")
	return Plan{
		Agent: Agent, Start: fmtClock(start), Finish: fmtClock(t), TotalMin: math.Round(t - start),
		Score: round1(clamp(scoreSum / float64(len(in.Items)))),
		Summary: []Summary{
			{"sum1", fmtClock(sunset-60) + "–" + fmtClock(sunset+20)},
			{"sum2", fmt.Sprintf("%.0f", lightSum/float64(len(in.Items)))},
		},
		Items: stops, Alerts: alerts, Recommendations: recs,
	}, nil
}

func DemoInput() Input {
	var in Input
	_ = json.Unmarshal([]byte(demoJSON), &in)
	return in
}
func DemoPlan() Plan {
	p, _ := PlanWalk(DemoInput())
	return p
}
func (p Plan) Text() string {
	var b strings.Builder
	fmt.Fprintf(&b, "ARA %d %s — demo (fictional data) (%s)\n", Num, Name, Date)
	fmt.Fprintf(&b, "Score: %v/100 · Finish %s · Total %.0f min\n", p.Score, p.Finish, p.TotalMin)
	fmt.Fprintf(&b, "Summary: %s · %s\nStops:\n", p.Summary[0].Value, p.Summary[1].Value)
	for _, s := range p.Items {
		fmt.Fprintf(&b, "  %s→%s %s (score %v) %s\n", s.Arrive, s.Depart, s.Name, s.Score, s.Note)
	}
	if len(p.Alerts) == 0 {
		b.WriteString("Alerts: none\n")
	}
	for _, al := range p.Alerts {
		fmt.Fprintf(&b, "Alert: %s — %s\n", al.Code, al.Item)
	}
	fmt.Fprintf(&b, "Recommendations: %s\n", strings.Join(p.Recommendations, ", "))
	return b.String()
}
