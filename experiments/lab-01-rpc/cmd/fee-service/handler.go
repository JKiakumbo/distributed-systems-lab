package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
)

type FeeRequest struct {
	AmountMinor int64 `json:"amountMinor"`
}

type FeeResponse struct {
	FeeMinor int64 `json:"feeMinor"`
}

func feeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	var request FeeRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		http.Error(w, "unexpected request body content", http.StatusBadRequest)
		return
	}

	if request.AmountMinor <= 0 {
		http.Error(w, "amount must be positive", http.StatusBadRequest)
		return
	}

	response := FeeResponse{
		FeeMinor: calculateFee(request.AmountMinor),
	}

	requestID := r.Header.Get("X-Request-ID")

	if requestID != "" {
		w.Header().Set("X-Request-ID", requestID)
	}

	w.Header().Set("Content-Type", "application/json")

	log.Printf(
		"request_id=%q amount_minor: %d fee_minor=%d",
		requestID,
		request.AmountMinor,
		response.FeeMinor,
	)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("response write failed: %v", err)
	}

}
