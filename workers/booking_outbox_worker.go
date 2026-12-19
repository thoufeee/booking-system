package workers

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/thoufeee/booking-system/models"
	"github.com/thoufeee/booking-system/repository"
	"github.com/thoufeee/common-system/nats"
)

// outbox booking worker model
type BookingOutboxWorker struct {
	Repository *repository.BookingOutboxRepository
	NATS       *nats.Client
	Logger     *slog.Logger

	BatchSize    int
	PollInterval time.Duration
}

func NewBookingOutboxWorker(
	repo *repository.BookingOutboxRepository,
	natsClient *nats.Client,
	logger *slog.Logger,
) *BookingOutboxWorker {

	return &BookingOutboxWorker{
		Repository:   repo,
		NATS:         natsClient,
		Logger:       logger,
		BatchSize:    50,
		PollInterval: 5 * time.Second,
	}
}

// to start worker
func (w *BookingOutboxWorker) Start(ctx context.Context) {
	w.Logger.Info("booking outbox worker started")

	// Process existing events immediately
	w.dispatch(ctx)

	ticker := time.NewTicker(w.PollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			w.Logger.Info("booking outbox worker stopping")
			return

		case <-ticker.C:
			w.dispatch(ctx)
		}
	}
}

// dispatch
func (w *BookingOutboxWorker) dispatch(ctx context.Context) {
	if ctx.Err() != nil {
		return
	}

	events, err := w.Repository.ClaimPendingEvents(
		ctx,
		w.BatchSize,
	)
	if err != nil {
		if ctx.Err() == nil {
			w.Logger.Error("failed to claim outbox events", "error", err)
		}
		return
	}

	if len(events) == 0 {
		return
	}

	w.Logger.Info("claimed outbox events", "count", len(events))

	for _, event := range events {
		if ctx.Err() != nil {
			// Unprocessed claims will be recovered after lock expiry
			return
		}

		w.publishEvent(event)
	}
}

// publish event
func (w *BookingOutboxWorker) publishEvent(
	outboxEvent models.BookingOutboxEvent,
) {
	var payload json.RawMessage

	if err := json.Unmarshal(outboxEvent.Payload, &payload); err != nil {
		w.markFailed(outboxEvent, err)
		return
	}

	event := nats.Event{
		ID:         outboxEvent.EventID,
		Type:       outboxEvent.Subject,
		Version:    1,
		Source:     "booking-service",
		OccurredAt: outboxEvent.CreatedAt,
		Payload:    payload,
	}

	if err := w.NATS.PublishEvent(event); err != nil {
		w.Logger.Error("failed to publish booking outbox event",
			"event_id", outboxEvent.EventID,
			"subject", outboxEvent.Subject,
			"attempt", outboxEvent.Attempts,
			"error", err,
		)

		w.markFailed(outboxEvent, err)
		return
	}

	// Use a separate short-lived context to persist the result,
	// even if application shutdown has started
	updateCtx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	if err := w.Repository.MarkPublished(updateCtx, outboxEvent); err != nil {
		w.Logger.Error("event published but database update failed",
			"event_id", outboxEvent.EventID,
			"error", err,
		)
		return
	}

	w.Logger.Info("booking outbox event published",
		"event_id", outboxEvent.EventID,
		"subject", outboxEvent.Subject,
	)
}

// to mark failed event
func (w *BookingOutboxWorker) markFailed(
	event models.BookingOutboxEvent,
	eventErr error,
) {
	updateCtx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	if err := w.Repository.MarkFailed(
		updateCtx,
		event,
		eventErr,
	); err != nil {
		w.Logger.Error("failed to update outbox event retry",
			"event_id", event.EventID,
			"error", err,
		)
	}
}
