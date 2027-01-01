package request

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// Vietnam has no daylight saving time.
var vietnam = time.FixedZone("ICT", 7*3600)

// RemindApprovers notifies whoever still has to decide on a step close to its
// deadline, once per activation of the step. A missed deadline changes nothing
// about who approves: it only shows as overdue.
func (s *Service) RemindApprovers(ctx context.Context) (int, error) {
	ids, err := s.db.ListDueReminders(ctx)
	if err != nil {
		return 0, err
	}
	sent := 0
	var errs []error
	for _, id := range ids {
		switch err := s.remind(ctx, id); {
		case err == nil:
			sent++
		case err == errStateChanged: // decided meanwhile, or reminded by another worker
		default:
			// One request that fails must not keep the others from being reminded.
			errs = append(errs, fmt.Errorf("request %s: %w", id, err))
		}
	}
	return sent, errors.Join(errs...)
}

func (s *Service) remind(ctx context.Context, id string) error {
	_, err := s.changeAsSystem(ctx, id, actDecide, func(t *txn) error {
		step, err := t.openStep()
		if err != nil {
			return err
		}
		if step == nil || step.DueAt == nil {
			return errStateChanged
		}
		n, err := t.q.TakeReminder(ctx, step.ID)
		if err != nil {
			return err
		}
		if n == 0 {
			return errStateChanged
		}
		waiting, err := t.pendingAssignees(step.ID)
		if err != nil {
			return err
		}
		text := "Bước " + step.Name + ", hạn duyệt " + step.DueAt.In(vietnam).Format("15:04 02/01/2006")
		if err := t.systemEvent("reminded", text); err != nil {
			return err
		}
		return t.notify("request.approval_reminder", waiting, text)
	})
	return err
}
