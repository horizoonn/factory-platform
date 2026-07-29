package grpc

import (
	"errors"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	inventoryv1 "github.com/horizoonn/factory-platform/order/internal/client/grpc/inventory/v1"
	paymentv1 "github.com/horizoonn/factory-platform/order/internal/client/grpc/payment/v1"
)

type Clients struct {
	Inventory     *inventoryv1.Client
	Payment       *paymentv1.Client
	inventoryConn *grpc.ClientConn
	paymentConn   *grpc.ClientConn
}

func NewClients(
	inventoryAddr string,
	inventoryTimeout time.Duration,
	paymentAddr string,
	paymentTimeout time.Duration,
) (*Clients, error) {
	inventoryConn, err := grpc.NewClient(
		inventoryAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("create inventory grpc client: %w", err)
	}

	paymentConn, err := grpc.NewClient(
		paymentAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		if closeErr := inventoryConn.Close(); closeErr != nil {
			err = fmt.Errorf(
				"close inventory connection: %w; original error: %w",
				closeErr,
				err,
			)
		}
		return nil, fmt.Errorf("create payment grpc client: %w", err)
	}

	return &Clients{
		Inventory:     inventoryv1.NewClient(inventoryConn, inventoryTimeout),
		Payment:       paymentv1.NewClient(paymentConn, paymentTimeout),
		inventoryConn: inventoryConn,
		paymentConn:   paymentConn,
	}, nil
}

func (c *Clients) Close() error {
	return errors.Join(
		c.inventoryConn.Close(),
		c.paymentConn.Close(),
	)
}

func (c *Clients) Connections() map[string]*grpc.ClientConn {
	return map[string]*grpc.ClientConn{
		"inventory": c.inventoryConn,
		"payment":   c.paymentConn,
	}
}
