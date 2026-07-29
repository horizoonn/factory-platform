package dispatcher

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/horizoonn/factory-platform/assembly/internal/outbox"
	"github.com/horizoonn/factory-platform/assembly/internal/outbox/mocks"
	"github.com/horizoonn/factory-platform/platform/pkg/kafka"
	"github.com/horizoonn/factory-platform/platform/pkg/logger"
)

func TestDispatcher_ProcessOne_Published(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	event := dispatcherEventFixture(1)
	repository := mocks.NewRepository(t)
	producer := mocks.NewProducer(t)
	dispatcher := newTestDispatcher(t, repository, producer)

	repository.EXPECT().
		ClaimOne(ctx, dispatcherWorkerID, dispatcherConfig().LeaseDuration).
		Return(event, true, nil).
		Once()
	producer.EXPECT().
		Publish(mock.Anything, event.Topic, kafka.Message{
			Key:     event.Key,
			Value:   event.Payload,
			Headers: kafka.TextHeaders(event.Headers),
		}).
		Return(nil).
		Once()
	repository.EXPECT().
		MarkPublished(ctx, dispatcherWorkerID, event.ID).
		Return(nil).
		Once()

	processed, err := dispatcher.processOne(ctx)

	require.NoError(t, err)
	assert.True(t, processed)
}

func TestDispatcher_ProcessOne_NoEvent(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := mocks.NewRepository(t)
	producer := mocks.NewProducer(t)
	dispatcher := newTestDispatcher(t, repository, producer)

	repository.EXPECT().
		ClaimOne(ctx, dispatcherWorkerID, dispatcherConfig().LeaseDuration).
		Return(outbox.Event{}, false, nil).
		Once()

	processed, err := dispatcher.processOne(ctx)

	require.NoError(t, err)
	assert.False(t, processed)
}

func TestDispatcher_ProcessOne_Rescheduled(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	event := dispatcherEventFixture(2)
	errPublish := errors.New("kafka unavailable")
	repository := mocks.NewRepository(t)
	producer := mocks.NewProducer(t)
	dispatcher := newTestDispatcher(t, repository, producer)
	nextAttemptAt := dispatcherNow.Add(2 * time.Second)

	repository.EXPECT().
		ClaimOne(ctx, dispatcherWorkerID, dispatcherConfig().LeaseDuration).
		Return(event, true, nil).
		Once()
	producer.EXPECT().
		Publish(mock.Anything, event.Topic, kafka.Message{
			Key:     event.Key,
			Value:   event.Payload,
			Headers: kafka.TextHeaders(event.Headers),
		}).
		Return(errPublish).
		Once()
	repository.EXPECT().
		Reschedule(ctx, dispatcherWorkerID, event.ID, nextAttemptAt, errPublish.Error()).
		Return(nil).
		Once()

	processed, err := dispatcher.processOne(ctx)

	require.NoError(t, err)
	assert.True(t, processed)
}

func TestDispatcher_ProcessOne_MaxAttempts(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	config := dispatcherConfig()
	event := dispatcherEventFixture(config.MaxAttempts)
	errPublish := errors.New("non-retryable publish failure")
	repository := mocks.NewRepository(t)
	producer := mocks.NewProducer(t)
	dispatcher := newTestDispatcher(t, repository, producer)

	repository.EXPECT().
		ClaimOne(ctx, dispatcherWorkerID, config.LeaseDuration).
		Return(event, true, nil).
		Once()
	producer.EXPECT().
		Publish(mock.Anything, event.Topic, kafka.Message{
			Key:     event.Key,
			Value:   event.Payload,
			Headers: kafka.TextHeaders(event.Headers),
		}).
		Return(errPublish).
		Once()
	repository.EXPECT().
		MarkFailed(ctx, dispatcherWorkerID, event.ID, errPublish.Error()).
		Return(nil).
		Once()

	processed, err := dispatcher.processOne(ctx)

	require.NoError(t, err)
	assert.True(t, processed)
}

func TestDispatcher_ProcessOne_ClaimError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	errRepository := errors.New("claim failed")
	repository := mocks.NewRepository(t)
	dispatcher := newTestDispatcher(t, repository, mocks.NewProducer(t))

	repository.EXPECT().
		ClaimOne(ctx, dispatcherWorkerID, dispatcherConfig().LeaseDuration).
		Return(outbox.Event{}, false, errRepository).
		Once()

	processed, err := dispatcher.processOne(ctx)

	assert.False(t, processed)
	require.ErrorIs(t, err, errRepository)
}

func TestDispatcher_ProcessOne_MarkPublishedError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	event := dispatcherEventFixture(1)
	errRepository := errors.New("mark published failed")
	repository := mocks.NewRepository(t)
	producer := mocks.NewProducer(t)
	dispatcher := newTestDispatcher(t, repository, producer)

	repository.EXPECT().
		ClaimOne(ctx, dispatcherWorkerID, dispatcherConfig().LeaseDuration).
		Return(event, true, nil).
		Once()
	producer.EXPECT().
		Publish(mock.Anything, event.Topic, dispatcherMessage(event)).
		Return(nil).
		Once()
	repository.EXPECT().
		MarkPublished(ctx, dispatcherWorkerID, event.ID).
		Return(errRepository).
		Once()

	processed, err := dispatcher.processOne(ctx)

	assert.True(t, processed)
	require.ErrorIs(t, err, errRepository)
}

func TestDispatcher_ProcessOne_RescheduleError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	event := dispatcherEventFixture(1)
	errPublish := errors.New("publish failed")
	errRepository := errors.New("reschedule failed")
	repository := mocks.NewRepository(t)
	producer := mocks.NewProducer(t)
	dispatcher := newTestDispatcher(t, repository, producer)

	repository.EXPECT().
		ClaimOne(ctx, dispatcherWorkerID, dispatcherConfig().LeaseDuration).
		Return(event, true, nil).
		Once()
	producer.EXPECT().
		Publish(mock.Anything, event.Topic, dispatcherMessage(event)).
		Return(errPublish).
		Once()
	repository.EXPECT().
		Reschedule(
			ctx,
			dispatcherWorkerID,
			event.ID,
			dispatcherNow.Add(time.Second),
			errPublish.Error(),
		).
		Return(errRepository).
		Once()

	processed, err := dispatcher.processOne(ctx)

	assert.True(t, processed)
	require.ErrorIs(t, err, errRepository)
}

func TestDispatcher_ProcessOne_MarkFailedError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	config := dispatcherConfig()
	event := dispatcherEventFixture(config.MaxAttempts)
	errPublish := errors.New("publish failed")
	errRepository := errors.New("mark failed failed")
	repository := mocks.NewRepository(t)
	producer := mocks.NewProducer(t)
	dispatcher := newTestDispatcher(t, repository, producer)

	repository.EXPECT().
		ClaimOne(ctx, dispatcherWorkerID, config.LeaseDuration).
		Return(event, true, nil).
		Once()
	producer.EXPECT().
		Publish(mock.Anything, event.Topic, dispatcherMessage(event)).
		Return(errPublish).
		Once()
	repository.EXPECT().
		MarkFailed(ctx, dispatcherWorkerID, event.ID, errPublish.Error()).
		Return(errRepository).
		Once()

	processed, err := dispatcher.processOne(ctx)

	assert.True(t, processed)
	require.ErrorIs(t, err, errRepository)
}

func TestDispatcher_ProcessOne_ParentContextCanceledDuringPublish(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	event := dispatcherEventFixture(1)
	repository := mocks.NewRepository(t)
	producer := mocks.NewProducer(t)
	dispatcher := newTestDispatcher(t, repository, producer)

	repository.EXPECT().
		ClaimOne(ctx, dispatcherWorkerID, dispatcherConfig().LeaseDuration).
		Return(event, true, nil).
		Once()
	producer.EXPECT().
		Publish(mock.Anything, event.Topic, dispatcherMessage(event)).
		RunAndReturn(func(context.Context, string, kafka.Message) error {
			cancel()
			return context.Canceled
		}).
		Once()

	processed, err := dispatcher.processOne(ctx)

	assert.True(t, processed)
	require.ErrorIs(t, err, context.Canceled)
}

func TestDispatcher_ProcessOne_PublishTimeoutIsRescheduled(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	event := dispatcherEventFixture(1)
	repository := mocks.NewRepository(t)
	producer := mocks.NewProducer(t)
	config := dispatcherConfig()
	config.PublishTimeout = time.Millisecond

	dispatcher, err := NewDispatcher(repository, producer, config, logger.NewNop())
	require.NoError(t, err)
	dispatcher.clock = func() time.Time { return dispatcherNow }

	repository.EXPECT().
		ClaimOne(ctx, dispatcherWorkerID, config.LeaseDuration).
		Return(event, true, nil).
		Once()
	producer.EXPECT().
		Publish(mock.Anything, event.Topic, dispatcherMessage(event)).
		RunAndReturn(func(ctx context.Context, _ string, _ kafka.Message) error {
			<-ctx.Done()
			return ctx.Err()
		}).
		Once()
	repository.EXPECT().
		Reschedule(
			ctx,
			dispatcherWorkerID,
			event.ID,
			dispatcherNow.Add(time.Second),
			context.DeadlineExceeded.Error(),
		).
		Return(nil).
		Once()

	processed, err := dispatcher.processOne(ctx)

	require.NoError(t, err)
	assert.True(t, processed)
}

func TestRetryBackoff(t *testing.T) {
	t.Parallel()

	tests := []struct {
		attempt int
		want    time.Duration
	}{
		{attempt: 1, want: time.Second},
		{attempt: 2, want: 2 * time.Second},
		{attempt: 4, want: 8 * time.Second},
		{attempt: 10, want: time.Minute},
	}

	for _, tt := range tests {
		got := retryBackoff(tt.attempt, time.Second, time.Minute)
		assert.Equal(t, tt.want, got)
	}
}

func TestTruncateError(t *testing.T) {
	t.Parallel()

	message := strings.Repeat("я", maxStoredErrorRunes+1)

	assert.Len(t, []rune(truncateError(message)), maxStoredErrorRunes)
}

const dispatcherWorkerID = "assembly-worker-1"

var dispatcherNow = time.Date(2026, time.July, 11, 10, 0, 0, 0, time.UTC)

func dispatcherConfig() Config {
	return Config{
		WorkerID:       dispatcherWorkerID,
		PollInterval:   250 * time.Millisecond,
		LeaseDuration:  30 * time.Second,
		PublishTimeout: 10 * time.Second,
		BaseBackoff:    time.Second,
		MaxBackoff:     time.Minute,
		MaxAttempts:    10,
	}
}

func newTestDispatcher(t *testing.T, repository Repository, producer Producer) *Dispatcher {
	t.Helper()

	dispatcher, err := NewDispatcher(
		repository,
		producer,
		dispatcherConfig(),
		logger.NewNop(),
	)
	require.NoError(t, err)
	dispatcher.clock = func() time.Time { return dispatcherNow }

	return dispatcher
}

func dispatcherEventFixture(attempts int) outbox.Event {
	return outbox.Event{
		ID:            uuid.MustParse("7d4a1f4f-07cc-48b2-b7c7-f6201f987001"),
		SourceEventID: uuid.MustParse("7d4a1f4f-07cc-48b2-b7c7-f6201f987002"),
		AggregateID:   uuid.MustParse("7d4a1f4f-07cc-48b2-b7c7-f6201f987003"),
		Topic:         "assembly.ship-assembled.v1",
		Key:           []byte("7d4a1f4f-07cc-48b2-b7c7-f6201f987003"),
		Payload:       []byte("payload"),
		Headers:       map[string]string{"event-type": "events.v1.ShipAssembled"},
		AvailableAt:   dispatcherNow,
		Attempts:      attempts,
	}
}

func dispatcherMessage(event outbox.Event) kafka.Message {
	return kafka.Message{
		Key:     event.Key,
		Value:   event.Payload,
		Headers: kafka.TextHeaders(event.Headers),
	}
}
