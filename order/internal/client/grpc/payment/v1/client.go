package paymentv1

import (
	"time"

	"google.golang.org/grpc"

	paymentpb "github.com/horizoonn/factory-platform/shared/pkg/proto/payment/v1"
)

type Client struct {
	client  paymentpb.PaymentServiceClient
	timeout time.Duration
}

func NewClient(conn grpc.ClientConnInterface, timeout time.Duration) *Client {
	return &Client{
		client:  paymentpb.NewPaymentServiceClient(conn),
		timeout: timeout,
	}
}
