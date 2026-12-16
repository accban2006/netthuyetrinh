package main

import (
	"context"
	"encoding/json"
	"testing"
)

func TestHandleValidOrder(t *testing.T) {
	var o Order
	if err := json.Unmarshal([]byte(`{"order_id":"A1","amount":25.5,"item":"Book"}`), &o); err != nil {
		t.Fatal(err)
	}
	r, err := handle(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	if r.OrderID != "A1" || r.Message != "Order A1: Book, 25.50 USD accepted" {
		t.Fatalf("unexpected receipt: %+v", r)
	}
}

func TestHandleRejectsInvalidOrder(t *testing.T) {
	for _, o := range []Order{{}, {ID: "A2", Amount: 0}, {Amount: 5}} {
		if _, err := handle(context.Background(), o); err == nil {
			t.Fatalf("expected error for %+v", o)
		}
	}
}

// Slide 9: field viết thường không được encoding/json điền -> giữ giá trị 0.
func TestLowercaseFieldStaysZero(t *testing.T) {
	var bad struct {
		amount float64
	}
	_ = json.Unmarshal([]byte(`{"amount":25.5}`), &bad)
	if bad.amount != 0 {
		t.Fatalf("lowercase field was filled: %v", bad.amount)
	}
}
