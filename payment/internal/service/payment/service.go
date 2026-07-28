package payment

import (
	"context"

	"github.com/google/uuid"

	"github.com/horizoonn/factory-platform/payment/internal/domain"
)

type Repository interface {
	CreatePayment(
		ctx context.Context,
		payment domain.Payment,
	) (domain.Payment, error)
}

type IDGenerator func() (uuid.UUID, error)

type Service struct {
	repository  Repository
	idGenerator IDGenerator
}

func NewService(
	repository Repository,
	idGenerator IDGenerator,
) *Service {
	return &Service{
		repository:  repository,
		idGenerator: idGenerator,
	}
}
