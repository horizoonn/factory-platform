package payment

import (
	"testing"

	"github.com/google/uuid"

	"github.com/horizoonn/factory-platform/payment/internal/domain"
	servicedto "github.com/horizoonn/factory-platform/payment/internal/service/dto"
	paymentmocks "github.com/horizoonn/factory-platform/payment/internal/service/mocks"
)

var (
	orderID       = uuid.MustParse("00000000-0000-0000-0000-000000000001")
	userID        = uuid.MustParse("00000000-0000-0000-0000-000000000002")
	transactionID = uuid.MustParse("00000000-0000-0000-0000-000000000003")
	retryID       = uuid.MustParse("00000000-0000-0000-0000-000000000004")
)

func validPayOrderInput() servicedto.PayOrderInput {
	return servicedto.PayOrderInput{
		OrderID:       orderID,
		UserID:        userID,
		PaymentMethod: domain.PaymentMethodCard,
	}
}

func newService(
	t *testing.T,
	id uuid.UUID,
) (*Service, *paymentmocks.Repository) {
	t.Helper()

	repository := paymentmocks.NewRepository(t)
	service := NewService(repository, func() (uuid.UUID, error) {
		return id, nil
	})

	return service, repository
}
