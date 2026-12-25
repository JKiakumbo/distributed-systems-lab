package main

import (
	"context"
	"fmt"
	"sort"
	"time"
)

func percentile(sorted []time.Duration, p int) time.Duration {
	if len(sorted) == 0 {
		return 0
	}

	rank := (p*len(sorted) + 99) / 100

	return sorted[rank]
}

func runBaseline(client *FeeClient) error {
	const (
		warmupCount  = 20
		requestCount = 500
		amount       = int64(10000)
		expectedFee  = int64(100)
	)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client.traceConnections = false

	runID := fmt.Sprintf("baseline-%d", time.Now().UnixNano())

	// Phase 1: Warm up the HTTP connection.
	for i := 0; i < warmupCount; i++ {
		fee, err := client.CalculateFee(ctx, amount, fmt.Sprintf("%s-warmup-%03d", runID, i+1))
		if err != nil {
			return fmt.Errorf("warm-up failed: %w", err)
		}

		if fee != expectedFee {
			return fmt.Errorf("unexpected warm-up fee: %d", fee)
		}
	}

	// Phase 2: Measure the workload.
	latencies := make([]time.Duration, 0, requestCount)

	attempted := 0
	failures := 0

	started := time.Now()

	for i := 0; i < requestCount; i++ {
		if ctx.Err() != nil {
			break
		}

		requestID := fmt.Sprintf("%s-%03d", runID, i+1)

		start := time.Now()

		fee, err := client.CalculateFee(ctx, amount, requestID)
		elapsed := time.Since(start)

		attempted++

		if err != nil || fee != expectedFee {
			failures++
			continue
		}

		latencies = append(latencies, elapsed)
	}

	duration := time.Since(started)

	// Phase 3: Calculate statistics
	sort.Slice(latencies, func(i, j int) bool {
		return latencies[i] < latencies[j]
	})

	successes := len(latencies)

	fmt.Println("\n--- BASELINE RESULTS ---")
	fmt.Printf("Run ID:        %s\n", runID)
	fmt.Printf("Warm-up:       %d\n", warmupCount)
	fmt.Printf("Attempted:     %d\n", attempted)
	fmt.Printf("Successful:    %d\n", successes)
	fmt.Printf("Failed:        %d\n", failures)
	fmt.Printf("Duration:      %v\n", duration)

	fmt.Printf(
		"Throughput:    %.2f successful req/s\n",
		float64(successes)/duration.Seconds(),
	)

	if successes > 0 {
		var total time.Duration

		for _, latency := range latencies {
			total += latency
		}

		average := total / time.Duration(successes)

		fmt.Printf("Average:       %v\n", average)
		fmt.Printf("Min:           %v\n", latencies[0])
		fmt.Printf("p50:           %v\n", percentile(latencies, 50))
		fmt.Printf("p95:           %v\n", percentile(latencies, 95))
		fmt.Printf("p99:           %v\n", percentile(latencies, 99))
		fmt.Printf("Max:           %v\n", latencies[successes-1])
	}

	if failures > 0 || attempted != requestCount {
		return fmt.Errorf("baseline did not complete successfully")
	}

	return nil

}
