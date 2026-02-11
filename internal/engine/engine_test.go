package engine

import "testing"

func TestRiskyInputHasHigherScore(t *testing.T) {
	safe := Analyze(Input{Text: "internal note"})
	risky := Analyze(Input{Text: "public admin token leaked"})
	if risky.Score <= safe.Score {
		t.Fatalf("expected risky score > safe score")
	}
}
