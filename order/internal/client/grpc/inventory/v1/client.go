package inventoryv1

import (
	"time"

	"google.golang.org/grpc"

	inventorypb "github.com/horizoonn/factory-platform/shared/pkg/proto/inventory/v1"
)

type Client struct {
	client  inventorypb.InventoryServiceClient
	timeout time.Duration
}

func NewClient(conn grpc.ClientConnInterface, timeout time.Duration) *Client {
	return &Client{
		client:  inventorypb.NewInventoryServiceClient(conn),
		timeout: timeout,
	}
}
