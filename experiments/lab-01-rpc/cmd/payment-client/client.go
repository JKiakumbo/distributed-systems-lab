package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptrace"
	"time"
)

type FeeClient struct {
	baseUrl          string
	httpClient       *http.Client
	traceConnections bool
}

func NewFeeClient(url string) *FeeClient {
	return &FeeClient{
		baseUrl:          url,
		traceConnections: true,
		httpClient: &http.Client{
			Timeout: 3 * time.Second,
		},
	}
}

type FeeRequest struct {
	AmountMinor int64 `json:"amountMinor"`
}

type FeeResponse struct {
	FeeMinor *int64 `json:"feeMinor"`
}

func (c *FeeClient) CalculateFee(
	ctx context.Context,
	amountMinor int64,
	requestID string,
) (int64, error) {
	payload, err := json.Marshal(FeeRequest{
		AmountMinor: amountMinor,
	})
	if err != nil {
		return 0, fmt.Errorf("encode request: %w", err)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.baseUrl+"/fees",
		bytes.NewReader(payload),
	)
	if err != nil {
		return 0, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Request-ID", requestID)
	if c.traceConnections {
		trace := &httptrace.ClientTrace{
			GotConn: func(info httptrace.GotConnInfo) {
				log.Printf(
					"request_id=%q connection_request_reused=%t",
					requestID,
					info.Reused,
				)
			},
		}

		req = req.WithContext(
			httptrace.WithClientTrace(req.Context(), trace),
		)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("remote call failed: %w", err)
	}
	defer resp.Body.Close()

	const maxResponseSize = 4096

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseSize+1))
	if err != nil {
		return 0, fmt.Errorf("read response: %w", err)
	}

	if len(body) > maxResponseSize {
		return 0, fmt.Errorf("response too large")
	}

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("fee service returned HTTP %d", resp.StatusCode)
	}

	var result FeeResponse

	if err := json.Unmarshal(body, &result); err != nil {
		return 0, fmt.Errorf("decode response: %w", err)
	}

	if result.FeeMinor == nil || *result.FeeMinor < 0 {
		return 0, fmt.Errorf("invalid fee response")
	}

	return *result.FeeMinor, nil

}
