package main

import (
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"sort"

	"github.com/prathamranka/copy-granularity-lab/internal/model"
)

func main() {
	profile := flag.String("profile", "paper", "scenario: paper, same-bytes, or custom")
	simulate := flag.Bool("simulate", false, "run the optional first-order cost model")
	bandwidth := flag.Float64("bandwidth-gbps", 100, "assumed effective bandwidth in decimal GB/s (simulation only)")
	submitUS := flag.Float64("submit-us", 2.2, "assumed host submission cost per copy in microseconds (simulation only)")
	inFlight := flag.Int("in-flight", 1, "assumed independent submission lanes (simulation only)")
	dataGB := flag.Float64("data-gb", 14.94, "custom scenario: transferred decimal GB")
	copiesPerGB := flag.Float64("copies-per-gb", 244141, "custom scenario: copy operations per decimal GB")
	avgCopyKB := flag.Float64("avg-copy-kb", 4.096, "custom scenario: average copy size in decimal KB")
	csvPath := flag.String("csv", "", "optional path to write a CSV report")
	jsonOut := flag.Bool("json", false, "print machine-readable JSON")
	flag.Parse()

	if *simulate && (*bandwidth <= 0 || *submitUS < 0 || *inFlight < 1) {
		fmt.Fprintln(os.Stderr, "for simulation: bandwidth must be > 0, submit-us >= 0, and in-flight >= 1")
		os.Exit(2)
	}

	profiles, err := chooseProfiles(*profile, *dataGB, *copiesPerGB, *avgCopyKB)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	var assumptions *model.Assumptions
	if *simulate {
		assumptions = &model.Assumptions{BandwidthGBps: *bandwidth, SubmitMicroseconds: *submitUS, InFlightLanes: *inFlight}
	}

	results := make([]model.Result, 0, len(profiles))
	for _, p := range profiles {
		r, err := model.Estimate(p, assumptions)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		results = append(results, r)
	}

	if *jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(results); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	} else {
		printReport(results, assumptions)
	}

	if *csvPath != "" {
		if err := writeCSV(*csvPath, results); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Fprintf(os.Stderr, "CSV written to %s\n", *csvPath)
	}
}

func chooseProfiles(name string, dataGB, copiesPerGB, avgCopyKB float64) ([]model.Profile, error) {
	switch name {
	case "paper":
		return model.PaperProfiles(), nil
	case "same-bytes":
		return []model.Profile{
			{Name: "large-chunks", DataGB: 16, CopiesPerGB: 7468, AvgCopyKB: 133.9, Source: "synthetic: fixed 16 GB, DeepSeek-like granularity"},
			{Name: "small-chunks", DataGB: 16, CopiesPerGB: 244141, AvgCopyKB: 4.096, Source: "synthetic: fixed 16 GB, Qwen-like granularity"},
		}, nil
	case "custom":
		if dataGB <= 0 || copiesPerGB <= 0 || avgCopyKB <= 0 {
			return nil, fmt.Errorf("custom scenario values must all be positive")
		}
		return []model.Profile{{Name: "custom", DataGB: dataGB, CopiesPerGB: copiesPerGB, AvgCopyKB: avgCopyKB, Source: "user supplied assumptions"}}, nil
	default:
		return nil, fmt.Errorf("unknown profile %q (use paper, same-bytes, or custom)", name)
	}
}

func printReport(results []model.Result, a *model.Assumptions) {
	fmt.Println("COPY GRANULARITY LAB")
	fmt.Println("KV-cache transfer measurements and copy granularity")
	fmt.Printf("%-18s %10s %14s %14s %16s\n", "MODEL", "DATA (GB)", "AVG COPY (KB)", "COPIES / GB", "TOTAL COPIES")
	fmt.Println("-----------------------------------------------------------------------------------------------")
	for _, r := range results {
		fmt.Printf("%-18s %10.2f %14.3f %14s %16s\n", r.Name, r.DataGB, r.AvgCopyKB, model.Int(r.CopiesPerGB), model.Int(r.TotalCopies))
	}
	if len(results) == 2 {
		byName := map[string]model.Result{}
		for _, r := range results {
			byName[r.Name] = r
		}
		if d, okD := byName["DeepSeek-V3"]; okD {
			if q, okQ := byName["Qwen3-235B"]; okQ && d.TotalCopies > 0 {
				fmt.Printf("\nQwen moves %.1f%% fewer bytes, but generates %.2fx as many total copy operations.\n", (1-q.DataGB/d.DataGB)*100, q.TotalCopies/d.TotalCopies)
			}
		}
	}
	fmt.Println("\nTotal copy counts are derived from rounded paper values: data GB × copies per GB.")
	if a != nil {
		fmt.Printf("\nOPTIONAL TOY MODEL ASSUMPTIONS: %.1f GB/s bandwidth | %.2f µs/copy | %d lanes\n", a.BandwidthGBps, a.SubmitMicroseconds, a.InFlightLanes)
		fmt.Printf("%-18s %16s %22s\n", "MODEL", "DATA FLOOR", "SERIAL SUBMISSION BUDGET")
		for _, r := range results {
			fmt.Printf("%-18s %13.3fs %19.3fs\n", r.Name, r.DataFloorSeconds, r.SubmissionBudgetSeconds)
		}
		fmt.Println("These are separate illustrative estimates, NOT measured wall-clock latency. Transfers overlap in real systems.")
	} else {
		fmt.Println("Run with -simulate to explore a deliberately simplified cost model using your own assumptions.")
	}
}

func writeCSV(path string, results []model.Result) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	w := csv.NewWriter(f)
	defer w.Flush()
	if err := w.Write([]string{"scenario", "data_gb", "copies_per_gb", "total_copies_derived", "avg_copy_kb", "data_floor_seconds_illustrative", "submission_budget_seconds_illustrative", "source"}); err != nil {
		return err
	}
	sort.Slice(results, func(i, j int) bool { return results[i].Name < results[j].Name })
	for _, r := range results {
		row := []string{r.Name, fmt.Sprintf("%.6f", r.DataGB), fmt.Sprintf("%.3f", r.CopiesPerGB), fmt.Sprintf("%.0f", r.TotalCopies), fmt.Sprintf("%.3f", r.AvgCopyKB), fmt.Sprintf("%.9f", r.DataFloorSeconds), fmt.Sprintf("%.9f", r.SubmissionBudgetSeconds), r.Source}
		if err := w.Write(row); err != nil {
			return err
		}
	}
	return w.Error()
}
