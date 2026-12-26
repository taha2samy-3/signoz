// Command loadtest seeds a SigNoz stack with telemetry and measures the query
// API under load. See docs/community/benchmarks.md.
package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}

	var err error
	switch os.Args[1] {
	case "seed":
		err = seed(os.Args[2:])
	case "run":
		err = run(os.Args[2:])
	default:
		usage()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "loadtest:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: loadtest seed|run [flags]")
	os.Exit(2)
}

// manifest describes the seeded data, so that every run asks for the same data.
type manifest struct {
	StartMs      int64             `json:"startMs"`
	EndMs        int64             `json:"endMs"`
	SmallTraceID string            `json:"smallTraceId"`
	LargeTraceID string            `json:"largeTraceId"`
	Ingestion    map[string]ingest `json:"ingestion"`
}

type ingest struct {
	Sent    int64   `json:"sent"`
	Stored  int64   `json:"stored"`
	Seconds float64 `json:"seconds"`
	PerSec  float64 `json:"perSecond"`
	Errors  int64   `json:"errors"`
}
