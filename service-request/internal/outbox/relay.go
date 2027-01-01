// Package outbox publishes the events stored next to the business data.
package outbox

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"service-request/gen/db"
	"service-request/internal/database"

	"github.com/twmb/franz-go/pkg/kgo"
)

const (
	batchSize = 100
	idleWait  = time.Second
	errorWait = 5 * time.Second
	sendLimit = 30 * time.Second
)

type Relay struct {
	db     *database.DB
	kafka  *kgo.Client
	logger *slog.Logger
}

func NewRelay(database *database.DB, kafka *kgo.Client, logger *slog.Logger) *Relay {
	return &Relay{db: database, kafka: kafka, logger: logger}
}

// Run publishes until ctx ends. Delivery is at least once: a crash between
// Kafka's acknowledgement and the commit sends the batch again.
func (r *Relay) Run(ctx context.Context) {
	for ctx.Err() == nil {
		n, err := r.publish(ctx)
		wait := idleWait
		switch {
		case err != nil && ctx.Err() == nil:
			r.logger.Error("publish outbox", "error", err)
			wait = errorWait
		case n == batchSize:
			continue
		}
		select {
		case <-ctx.Done():
		case <-time.After(wait):
		}
	}
}

func (r *Relay) publish(ctx context.Context) (int, error) {
	count := 0
	err := r.db.WithTx(ctx, func(q *db.Queries) error {
		// One relay at a time, otherwise two workers could swap the events of a request.
		mine, err := q.TryLockRelay(ctx)
		if err != nil || !mine {
			return err
		}
		rows, err := q.ListUnpublished(ctx, batchSize)
		if err != nil || len(rows) == 0 {
			return err
		}
		records := make([]*kgo.Record, 0, len(rows))
		seqs := make([]int64, 0, len(rows))
		for _, e := range rows {
			records = append(records, &kgo.Record{Topic: e.Topic, Key: []byte(e.MessageKey), Value: e.Payload})
			seqs = append(seqs, e.Seq)
		}
		sendCtx, cancel := context.WithTimeout(ctx, sendLimit)
		defer cancel()
		if err := r.kafka.ProduceSync(sendCtx, records...).FirstErr(); err != nil {
			return fmt.Errorf("produce: %w", err)
		}
		count = len(rows)
		return q.MarkPublished(ctx, seqs)
	})
	return count, err
}
