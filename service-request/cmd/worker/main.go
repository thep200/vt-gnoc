// Command worker runs the background jobs: organisation copy, outbox relay, notifications and deadlines.
package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"service-request/config"
	"service-request/internal/authclient"
	"service-request/internal/database"
	"service-request/internal/event"
	"service-request/internal/notify"
	"service-request/internal/org"
	"service-request/internal/outbox"
	"service-request/internal/request"

	"github.com/twmb/franz-go/pkg/kgo"
)

const (
	closeInterval   = 5 * time.Minute
	remindInterval  = time.Minute
	cleanupInterval = time.Hour
	keepKeys        = 24 * time.Hour
	// Longer than Kafka keeps events (7 days by default), so a replay is still recognised.
	keepEvents = 30 * 24 * time.Hour
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("worker stopped", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if len(cfg.KafkaBrokers) == 0 {
		return errors.New("SR_KAFKA_BROKERS is required")
	}
	db, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	auth, err := authclient.New(cfg.AuthGRPCAddr, cfg.InternalSecret)
	if err != nil {
		return err
	}
	defer auth.Close()

	producer, err := kgo.NewClient(kgo.SeedBrokers(cfg.KafkaBrokers...), kgo.AllowAutoTopicCreation())
	if err != nil {
		return err
	}
	defer producer.Close()
	consumer, err := kgo.NewClient(
		kgo.SeedBrokers(cfg.KafkaBrokers...), kgo.ConsumerGroup(notify.Group), kgo.ConsumeTopics(event.Topic),
		kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()), kgo.DisableAutoCommit(), kgo.AllowAutoTopicCreation(),
	)
	if err != nil {
		return err
	}
	defer consumer.Close()

	projection := org.NewProjection(db, auth)
	requests := request.NewService(db)

	var jobs sync.WaitGroup
	jobs.Go(func() { outbox.NewRelay(db, producer, logger).Run(ctx) })
	jobs.Go(func() {
		notify.NewConsumer(db, consumer, notify.NewSender(cfg.SMTP, logger), cfg.WebURL, logger).Run(ctx)
	})
	jobs.Go(func() {
		every(ctx, cfg.OrgPullInterval, logger, "pull organisation", func(ctx context.Context) error {
			_, err := projection.Pull(ctx)
			return err
		})
	})
	jobs.Go(func() {
		every(ctx, closeInterval, logger, "close expired requests", func(ctx context.Context) error {
			n, err := requests.CloseExpired(ctx, cfg.AutoCloseAfter)
			if n > 0 {
				logger.Info("closed unconfirmed requests", "count", n)
			}
			return err
		})
	})
	jobs.Go(func() {
		every(ctx, remindInterval, logger, "remind approvers", func(ctx context.Context) error {
			n, err := requests.RemindApprovers(ctx)
			if n > 0 {
				logger.Info("reminded approvers", "count", n)
			}
			return err
		})
	})
	jobs.Go(func() {
		every(ctx, cleanupInterval, logger, "clean up", func(ctx context.Context) error {
			now := time.Now()
			return errors.Join(
				db.DeleteOldIdempotencyKeys(ctx, now.Add(-keepKeys)),
				db.DeleteOldOutbox(ctx, now.Add(-keepEvents)),
				db.DeleteOldProcessed(ctx, now.Add(-keepEvents)),
			)
		})
	})
	logger.Info("worker running")
	jobs.Wait()
	return nil
}

// every runs fn now and then at each interval until ctx ends.
func every(ctx context.Context, interval time.Duration, logger *slog.Logger, name string, fn func(context.Context) error) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if err := fn(ctx); err != nil && ctx.Err() == nil {
			logger.Error(name, "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
