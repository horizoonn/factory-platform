//go:build integration

package integration

import (
	"context"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/horizoonn/factory-platform/payment/internal/domain"
	paymentrepo "github.com/horizoonn/factory-platform/payment/internal/repository/payment"
)

func TestPaymentRepository_CreatePayment(t *testing.T) {
	testEnv.truncatePayments(t)
	repository := paymentrepo.NewRepository(testEnv.pool)
	input := paymentFixture()

	created, err := repository.CreatePayment(testContext(t), input)

	require.NoError(t, err)
	assert.Equal(t, input.TransactionID, created.TransactionID)
	assert.Equal(t, input.OrderID, created.OrderID)
	assert.Equal(t, input.UserID, created.UserID)
	assert.Equal(t, input.PaymentMethod, created.PaymentMethod)
	assert.False(t, created.CreatedAt.IsZero())
	require.Equal(t, 1, paymentCount(t))
}

func TestPaymentRepository_CreatePayment_Idempotent(t *testing.T) {
	testEnv.truncatePayments(t)
	repository := paymentrepo.NewRepository(testEnv.pool)
	first := paymentFixture()
	second := first
	second.TransactionID = uuid.New()

	created, err := repository.CreatePayment(testContext(t), first)
	require.NoError(t, err)
	retried, err := repository.CreatePayment(testContext(t), second)

	require.NoError(t, err)
	assert.Equal(t, created.TransactionID, retried.TransactionID)
	require.Equal(t, 1, paymentCount(t))
}

func TestPaymentRepository_CreatePayment_Conflict(t *testing.T) {
	tests := []struct {
		name   string
		change func(*domain.Payment)
	}{
		{name: "different user", change: func(payment *domain.Payment) {
			payment.UserID = uuid.New()
		}},
		{name: "different payment method", change: func(payment *domain.Payment) {
			payment.PaymentMethod = domain.PaymentMethodSBP
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testEnv.truncatePayments(t)
			repository := paymentrepo.NewRepository(testEnv.pool)
			first := paymentFixture()
			_, err := repository.CreatePayment(testContext(t), first)
			require.NoError(t, err)

			conflicting := first
			conflicting.TransactionID = uuid.New()
			tt.change(&conflicting)
			_, err = repository.CreatePayment(testContext(t), conflicting)

			require.ErrorIs(t, err, domain.ErrPaymentConflict)
			require.Equal(t, 1, paymentCount(t))
		})
	}
}

func TestPaymentRepository_CreatePayment_ConcurrentRetry(t *testing.T) {
	testEnv.truncatePayments(t)
	repository := paymentrepo.NewRepository(testEnv.pool)
	first := paymentFixture()
	second := first
	second.TransactionID = uuid.New()

	results := make(chan domain.Payment, 2)
	errors := make(chan error, 2)
	var waitGroup sync.WaitGroup
	for _, payment := range []domain.Payment{first, second} {
		waitGroup.Add(1)
		go func() {
			defer waitGroup.Done()
			result, err := repository.CreatePayment(context.Background(), payment)
			results <- result
			errors <- err
		}()
	}
	waitGroup.Wait()
	close(results)
	close(errors)

	for err := range errors {
		require.NoError(t, err)
	}
	var transactionID uuid.UUID
	for result := range results {
		if transactionID == uuid.Nil {
			transactionID = result.TransactionID
		}
		assert.Equal(t, transactionID, result.TransactionID)
	}
	require.Equal(t, 1, paymentCount(t))
}

func TestPaymentRepository_CreatePayment_InvalidPaymentMethod(t *testing.T) {
	testEnv.truncatePayments(t)
	repository := paymentrepo.NewRepository(testEnv.pool)
	input := paymentFixture()
	input.PaymentMethod = domain.PaymentMethod("CASH")

	_, err := repository.CreatePayment(testContext(t), input)

	require.Error(t, err)
	var postgresError *pgconn.PgError
	require.ErrorAs(t, err, &postgresError)
	assert.Equal(t, "23514", postgresError.Code)
	require.Equal(t, 0, paymentCount(t))
}

func TestPaymentRepository_CreatePayment_ContextCanceled(t *testing.T) {
	testEnv.truncatePayments(t)
	repository := paymentrepo.NewRepository(testEnv.pool)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := repository.CreatePayment(ctx, paymentFixture())

	require.ErrorIs(t, err, context.Canceled)
	require.Equal(t, 0, paymentCount(t))
}

func paymentFixture() domain.Payment {
	return domain.Payment{
		TransactionID: uuid.MustParse("7d4a1f4f-07cc-48b2-b7c7-f6201f985001"),
		OrderID:       uuid.MustParse("7d4a1f4f-07cc-48b2-b7c7-f6201f985002"),
		UserID:        uuid.MustParse("7d4a1f4f-07cc-48b2-b7c7-f6201f985003"),
		PaymentMethod: domain.PaymentMethodCard,
	}
}

func paymentCount(t *testing.T) int {
	t.Helper()
	var count int
	err := testEnv.pool.QueryRow(
		testContext(t),
		"SELECT COUNT(*) FROM platform.payments",
	).Scan(&count)
	require.NoError(t, err)
	return count
}
