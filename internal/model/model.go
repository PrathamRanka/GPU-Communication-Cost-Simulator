package model

import (
	"errors"
	"math"
)

type Profile struct {
	Name        string  `json:"name"`
	DataGB      float64 `json:"data_gb"`
	CopiesPerGB float64 `json:"copies_per_gb"`
	AvgCopyKB   float64 `json:"average_copy_kb"`
	Source      string  `json:"source"`
}

type Assumptions struct {
	BandwidthGBps      float64 `json:"assumed_bandwidth_gbps"`
	SubmitMicroseconds float64 `json:"assumed_submit_microseconds"`
	InFlightLanes      int     `json:"assumed_submission_lanes"`
}

type Result struct {
	Name                    string  `json:"name"`
	DataGB                  float64 `json:"data_gb"`
	CopiesPerGB             float64 `json:"copies_per_gb"`
	TotalCopies             float64 `json:"estimated_total_copies_derived"`
	AvgCopyKB               float64 `json:"average_copy_kb"`
	DataFloorSeconds        float64 `json:"data_transfer_floor_seconds_illustrative,omitempty"`
	SubmissionBudgetSeconds float64 `json:"serialized_submission_budget_seconds_illustrative,omitempty"`
	Source                  string  `json:"source"`
}

func PaperProfiles() []Profile {
	return []Profile{
		{Name: "DeepSeek-V3", DataGB: 22.22, CopiesPerGB: 7468, AvgCopyKB: 133.9, Source: "arXiv:2612.27520, Section 5 / Figure 8"},
		{Name: "Qwen3-235B", DataGB: 14.94, CopiesPerGB: 244141, AvgCopyKB: 4.096, Source: "arXiv:2612.27520, Section 5 / Figure 8"},
	}
}

func Estimate(p Profile, a *Assumptions) (Result, error) {
	if p.DataGB <= 0 || p.CopiesPerGB <= 0 || p.AvgCopyKB <= 0 {
		return Result{}, errors.New("profile data, copies per GB, and average copy size must be positive")
	}

	r := Result{
		Name: p.Name, DataGB: p.DataGB, CopiesPerGB: p.CopiesPerGB,
		TotalCopies: p.DataGB * p.CopiesPerGB, AvgCopyKB: p.AvgCopyKB, Source: p.Source,
	}
	if a == nil {
		return r, nil
	}
	if a.BandwidthGBps <= 0 || a.SubmitMicroseconds < 0 || a.InFlightLanes < 1 {
		return Result{}, errors.New("invalid simulation assumptions: bandwidth > 0, submit overhead >= 0, lanes >= 1 required")
	}

	// These are deliberately separate, first-order estimates. Do not add them
	// and call the result wall-clock latency: actual GPU copies overlap.
	r.DataFloorSeconds = p.DataGB / a.BandwidthGBps
	r.SubmissionBudgetSeconds = (r.TotalCopies * a.SubmitMicroseconds / 1_000_000) / float64(a.InFlightLanes)
	return r, nil
}

func Int(v float64) string {
	return comma(int64(math.Round(v)))
}

func comma(n int64) string {
	neg := n < 0
	if neg {
		n = -n
	}
	s := fmtInt(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	if neg {
		return "-" + s
	}
	return s
}

func fmtInt(n int64) string {
	if n == 0 {
		return "0"
	}
	var b [24]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
