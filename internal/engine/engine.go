package engine

import "strings"

type Input struct {
	Text string
}

type Finding struct {
	Category string  `json:"category"`
	Score    float64 `json:"score"`
	Summary  string  `json:"summary"`
}

func Analyze(in Input) Finding {
	t := strings.ToLower(strings.TrimSpace(in.Text))
	score := 0.15
	if strings.Contains(t, "admin") {
		score += 0.2
	}
	if strings.Contains(t, "token") || strings.Contains(t, "secret") {
		score += 0.25
	}
	if strings.Contains(t, "public") || strings.Contains(t, "internet") {
		score += 0.2
	}
	if score > 1.0 {
		score = 1.0
	}
	category := "low"
	if score >= 0.75 {
		category = "critical"
	} else if score >= 0.5 {
		category = "high"
	} else if score >= 0.3 {
		category = "medium"
	}
	return Finding{Category: category, Score: score, Summary: "Analyzes beacon-like telemetry narratives and returns prioritized anomaly findings."}
}
