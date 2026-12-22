package model

import (
	"math"
	"testing"
)

func TestPaperProfilesShowCopyGranularityMismatch(t *testing.T) {
	profiles := PaperProfiles()
	deepSeek, err := Estimate(profiles[0], nil)
	if err != nil {
		t.Fatal(err)
	}
	qwen, err := Estimate(profiles[1], nil)
	if err != nil {
		t.Fatal(err)
	}
	if !(qwen.DataGB < deepSeek.DataGB) {
		t.Fatalf("expected Qwen to move fewer GB")
	}
	ratio := qwen.TotalCopies / deepSeek.TotalCopies
	if math.Abs(ratio-22) > 0.2 {
		t.Fatalf("expected about 22x copies, got %.3fx", ratio)
	}
}

func TestToyModelKeepsEstimatesSeparate(t *testing.T) {
	p := PaperProfiles()[0]
	r, err := Estimate(p, &Assumptions{BandwidthGBps: 100, SubmitMicroseconds: 2.2, InFlightLanes: 2})
	if err != nil {
		t.Fatal(err)
	}
	if r.DataFloorSeconds <= 0 || r.SubmissionBudgetSeconds <= 0 {
		t.Fatal("expected both illustrative estimates")
	}
}

func TestEstimateRejectsInvalidInputs(t *testing.T) {
	_, err := Estimate(Profile{Name: "bad", DataGB: 1}, nil)
	if err == nil {
		t.Fatal("expected invalid profile error")
	}
	_, err = Estimate(PaperProfiles()[0], &Assumptions{BandwidthGBps: 0, InFlightLanes: 1})
	if err == nil {
		t.Fatal("expected invalid assumption error")
	}
}
