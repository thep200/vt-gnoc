// Package notify tells people about the requests that concern them.
package notify

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"service-request/gen/db"
	"service-request/internal/database"
	"service-request/internal/event"
	"service-request/internal/org"

	"github.com/twmb/franz-go/pkg/kgo"
)

const (
	Group    = "sr-notification"
	attempts = 3
)

type Message struct {
	To      org.Employee
	Subject string
	Body    string
}

type Sender interface {
	Send(ctx context.Context, m Message) error
}

type Consumer struct {
	db     *database.DB
	kafka  *kgo.Client
	sender Sender
	webURL string
	logger *slog.Logger
	// backoff between attempts, multiplied by the attempt number.
	backoff time.Duration
}

func NewConsumer(database *database.DB, kafka *kgo.Client, sender Sender, webURL string, logger *slog.Logger) *Consumer {
	return &Consumer{db: database, kafka: kafka, sender: sender, webURL: webURL, logger: logger, backoff: 2 * time.Second}
}

// Run consumes until ctx ends. Offsets are committed only after an event is handled.
func (c *Consumer) Run(ctx context.Context) {
	for {
		fetches := c.kafka.PollFetches(ctx)
		if ctx.Err() != nil || fetches.IsClientClosed() {
			return
		}
		fetches.EachError(func(topic string, partition int32, err error) {
			c.logger.Error("fetch events", "topic", topic, "partition", partition, "error", err)
		})
		var done []*kgo.Record
		fetches.EachRecord(func(r *kgo.Record) {
			if ctx.Err() != nil {
				return
			}
			c.handle(ctx, r)
			if ctx.Err() == nil {
				done = append(done, r)
			}
		})
		if len(done) == 0 {
			continue
		}
		if err := c.kafka.CommitRecords(ctx, done...); err != nil && ctx.Err() == nil {
			c.logger.Error("commit offsets", "error", err)
		}
	}
}

// handle never blocks the partition for good: a notification that keeps failing is logged and dropped.
func (c *Consumer) handle(ctx context.Context, r *kgo.Record) {
	var e event.Event
	if err := json.Unmarshal(r.Value, &e); err != nil || e.ID == "" {
		c.logger.Error("skip unreadable event", "offset", r.Offset, "partition", r.Partition, "error", err)
		return
	}
	for _, userID := range e.Recipients {
		if userID == e.ActorID {
			continue
		}
		var err error
		for attempt := 1; attempt <= attempts; attempt++ {
			if err = c.deliver(ctx, e, userID); err == nil || ctx.Err() != nil {
				break
			}
			select {
			case <-ctx.Done():
			case <-time.After(time.Duration(attempt) * c.backoff):
			}
		}
		if err != nil {
			c.logger.Error("notification not delivered", "event_id", e.ID, "type", e.Type, "user_id", userID, "error", err)
		}
	}
}

// deliver sends once per event and recipient, even when Kafka redelivers the event.
func (c *Consumer) deliver(ctx context.Context, e event.Event, userID string) error {
	return c.db.WithTx(ctx, func(q *db.Queries) error {
		n, err := q.MarkProcessed(ctx, db.MarkProcessedParams{Consumer: Group + ":" + userID, EventID: e.ID})
		if err != nil || n == 0 {
			return err
		}
		dir, err := org.Load(ctx, q)
		if err != nil {
			return err
		}
		to, ok := dir.Employee(userID)
		if !ok || !to.Active {
			return nil
		}
		m, err := c.compose(e, dir)
		if err != nil {
			c.logger.Warn("event without a message", "type", e.Type)
			return nil
		}
		m.To = to
		return c.sender.Send(ctx, m)
	})
}

var errNoText = errors.New("no text for this event")

func (c *Consumer) compose(e event.Event, dir *org.Directory) (Message, error) {
	texts := map[string]string{
		"request.approval_needed":   "Yêu cầu đang chờ bạn duyệt",
		"request.approval_reminder": "Nhắc bạn duyệt yêu cầu",
		"request.step_blocked":      "Yêu cầu bị kẹt vì không có người duyệt",
		"request.approved":          "Yêu cầu đã được duyệt",
		"request.rejected":          "Yêu cầu bị từ chối",
		"request.returned":          "Yêu cầu cần bổ sung thông tin",
		"request.cancelled":         "Yêu cầu đã bị huỷ, bạn không cần duyệt nữa",
		"request.claimed":           "Yêu cầu đã có người xử lý",
		"request.assigned":          "Bạn được phân công xử lý yêu cầu",
		"request.released":          "Yêu cầu đã trả về hàng đợi",
		"request.resolved":          "Yêu cầu đã xử lý xong, hãy xác nhận",
		"request.reopened":          "Yêu cầu được mở lại",
		"request.closed":            "Yêu cầu đã đóng",
	}
	text, ok := texts[e.Type]
	if !ok {
		return Message{}, errNoText
	}
	body := fmt.Sprintf("%s\n\n%s: %s\n", text, e.Code, e.Title)
	if e.ActorID != "" {
		body += "Người thao tác: " + dir.Name(e.ActorID) + "\n"
	}
	if e.Comment != "" {
		body += "Nội dung: " + e.Comment + "\n"
	}
	if c.webURL != "" {
		body += "\n" + c.webURL + "/requests/" + e.RequestID + "\n"
	}
	return Message{Subject: fmt.Sprintf("[%s] %s", e.Code, text), Body: body}, nil
}
