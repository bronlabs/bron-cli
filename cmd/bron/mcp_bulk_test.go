package main

import "testing"

func TestBulkCreateCapCoversEveryInputShape(t *testing.T) {
	batch := func(n int) []any {
		txs := make([]any, n)
		for i := range txs {
			txs[i] = map[string]any{"accountId": "a"}
		}
		return txs
	}
	shapes := map[string]func(n int) map[string]any{
		"body":      func(n int) map[string]any { return map[string]any{"body": map[string]any{"transactions": batch(n)}} },
		"top level": func(n int) map[string]any { return map[string]any{"transactions": batch(n)} },
		"overlay": func(n int) map[string]any {
			return map[string]any{"body": map[string]any{"transactions": batch(1)}, "transactions": batch(n)}
		},
	}
	for name, shape := range shapes {
		t.Run(name, func(t *testing.T) {
			if err := validateBulkCreateCap(shape(MaxBulkCreateTransactions)); err != nil {
				t.Errorf("%d transactions rejected: %v", MaxBulkCreateTransactions, err)
			}
			if err := validateBulkCreateCap(shape(MaxBulkCreateTransactions + 1)); err == nil {
				t.Errorf("%d transactions accepted", MaxBulkCreateTransactions+1)
			}
		})
	}
}
