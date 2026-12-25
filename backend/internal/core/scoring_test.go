package core

import "testing"

func TestOfferScoreUsesDocumentedWeights(t *testing.T) {
	got := OfferScore(100, 80, 60, 90, 70)
	if got != 85 {
		t.Fatalf("OfferScore() = %v, want 85", got)
	}
}

func TestOfferScoreClampsInputs(t *testing.T) {
	got := OfferScore(-10, 120, 200, 100, 100)
	if got != 60 {
		t.Fatalf("OfferScore() = %v, want 60 after clamping", got)
	}
}
