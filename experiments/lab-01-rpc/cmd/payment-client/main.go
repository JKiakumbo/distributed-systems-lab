package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"time"
)

func main() {

	baseline := flag.Bool("baseline", false, "Run the performance baseline")

	flag.Parse()

	client := NewFeeClient("http://127.0.0.1:8081")

	if *baseline {
		if err := runBaseline(client); err != nil {
			log.Fatal(err)
		}

		return
	}

	amounts := []int64{10000, 5000, 20000}

	for i, amount := range amounts {
		requestID := fmt.Sprintf("client-req-%03d", i+1)

		start := time.Now()

		fee, err := client.CalculateFee(
			context.Background(),
			amount,
			requestID,
		)
		elapsed := time.Since(start)
		if err != nil {
			log.Printf(
				"request_id=%q error=%v duration=%v",
				requestID,
				err,
				elapsed,
			)
			continue
		}

		log.Printf(
			"request_id=%q amount=%d fee=%d duration=%v",
			requestID,
			amount,
			fee,
			elapsed,
		)
	}

}
