// Lambda function demo cho bài thuyết trình "Serverless Computing with AWS Lambda & Go".
// Slide 8: handler + lambda.Start | Slide 9: struct input | Slide 10: init() | Slide 11: log.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-lambda-go/lambdacontext"
)

// Slide 9: field viết hoa để encoding/json điền được; tag ánh xạ tên key JSON.
type Order struct {
	ID     string  `json:"order_id"`
	Amount float64 `json:"amount"`
	Item   string  `json:"item"`
}

type Receipt struct {
	OrderID string `json:"order_id"`
	Message string `json:"message"`
	ColdAt  string `json:"instance_started_at"`
}

// Slide 10: setup dùng chung cho mọi request của cùng một instance (thực tế: SDK client, DB connection).
// Không lưu dữ liệu của người dùng ở đây.
var startedAt time.Time

func init() {
	startedAt = time.Now()
	log.Printf("init() runs once: instance started")
}

func handle(ctx context.Context, o Order) (Receipt, error) {
	if lc, ok := lambdacontext.FromContext(ctx); ok {
		log.Printf("request id %s", lc.AwsRequestID)
	}
	if o.ID == "" || o.Amount <= 0 {
		return Receipt{}, errors.New("invalid order: order_id required and amount must be > 0")
	}
	log.Printf("order %s received", o.ID) // Slide 11
	return Receipt{
		OrderID: o.ID,
		Message: fmt.Sprintf("Order %s: %s, %.2f USD accepted", o.ID, o.Item, o.Amount),
		ColdAt:  startedAt.Format(time.RFC3339Nano),
	}, nil
}

func main() {
	lambda.Start(handle) // Slide 8: nối handler vào Lambda Runtime API
}
