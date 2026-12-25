for i in 1 2 3; do
  go run ./cmd/payment-client -baseline \
    2>&1 | tee "evidence/baseline-run-${i}.txt"
done