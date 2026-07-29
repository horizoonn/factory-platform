package assembly

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/horizoonn/factory-platform/assembly/internal/domain"
)

func (s *Service) Assemble(ctx context.Context, event domain.OrderPaidEvent) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := validateOrderPaidEvent(event); err != nil {
		return err
	}

	eventID, err := s.idGenerator()
	if err != nil {
		return fmt.Errorf("generate ShipAssembled event uuid: %w", err)
	}
	if eventID == uuid.Nil {
		return errors.New("generated ShipAssembled event uuid is nil")
	}

	availableAt := s.clock().UTC().Add(buildDuration)
	shipAssembled := domain.ShipAssembledEvent{
		ID:           eventID,
		OrderID:      event.OrderID,
		UserID:       event.UserID,
		BuildTimeSec: int64(buildDuration.Seconds()),
		OccurredAt:   availableAt,
	}

	outboxEvent, err := s.shipAssembledEncoder.Encode(shipAssembled)
	if err != nil {
		return fmt.Errorf("encode ShipAssembled event: %w", err)
	}
	outboxEvent.SourceEventID = event.ID

	if _, err := s.outbox.Enqueue(ctx, outboxEvent); err != nil {
		return fmt.Errorf("schedule ShipAssembled event: %w", err)
	}

	return nil
}

func validateOrderPaidEvent(event domain.OrderPaidEvent) error {
	if event.ID == uuid.Nil {
		return domain.ErrEventIDRequired
	}
	if event.OrderID == uuid.Nil {
		return domain.ErrOrderIDRequired
	}
	if event.UserID == uuid.Nil {
		return domain.ErrUserIDRequired
	}
	if strings.TrimSpace(event.PaymentMethod) == "" {
		return domain.ErrPaymentMethodRequired
	}
	if event.TransactionID == uuid.Nil {
		return domain.ErrTransactionIDRequired
	}
	if event.OccurredAt.IsZero() {
		return domain.ErrOccurredAtRequired
	}

	return nil
}
