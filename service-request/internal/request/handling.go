package request

import (
	"context"
	"time"

	"service-request/internal/apperr"
)

// Claim takes an approved request out of the unit's queue.
func (s *Service) Claim(ctx context.Context, actor Actor, id string) (*Detail, error) {
	return s.change(ctx, actor, id, actClaim, func(t *txn) error {
		if !t.worksInQueue(actor.ID) {
			return apperr.Forbidden("Chỉ thành viên đơn vị xử lý được nhận")
		}
		t.req.HandlerID = &actor.ID
		if err := t.event("claimed", ""); err != nil {
			return err
		}
		return t.notify("request.claimed", []string{t.req.RequesterID}, "")
	})
}

func (s *Service) Assign(ctx context.Context, actor Actor, id, handlerID string) (*Detail, error) {
	return s.change(ctx, actor, id, actAssign, func(t *txn) error {
		if !t.managesQueue() {
			return apperr.Forbidden("Chỉ trưởng đơn vị xử lý hoặc quản trị được phân công")
		}
		if !t.dir.IsActive(handlerID) || !t.worksInQueue(handlerID) {
			return apperr.Invalid("Người xử lý phải thuộc đơn vị xử lý")
		}
		t.req.HandlerID = &handlerID
		if err := t.event("assigned", t.dir.Name(handlerID)); err != nil {
			return err
		}
		return t.notify("request.assigned", []string{handlerID}, "")
	})
}

// Release puts the request back in the queue.
func (s *Service) Release(ctx context.Context, actor Actor, id string) (*Detail, error) {
	return s.change(ctx, actor, id, actRelease, func(t *txn) error {
		if !t.isHandler() && !t.managesQueue() {
			return apperr.Forbidden("Chỉ người xử lý hoặc trưởng đơn vị xử lý được trả về hàng đợi")
		}
		t.req.HandlerID = nil
		if err := t.event("released", ""); err != nil {
			return err
		}
		return t.notify("request.released", nil, "")
	})
}

func (s *Service) Resolve(ctx context.Context, actor Actor, id, note string) (*Detail, error) {
	note, err := optionalText(note, "Kết quả xử lý")
	if err != nil {
		return nil, err
	}
	return s.change(ctx, actor, id, actResolve, func(t *txn) error {
		if !t.isHandler() {
			return apperr.Forbidden("Chỉ người xử lý được báo hoàn thành")
		}
		now := time.Now()
		t.req.Resolution, t.req.ResolvedAt = note, &now
		if err := t.event("resolved", note); err != nil {
			return err
		}
		return t.notify("request.resolved", []string{t.req.RequesterID}, note)
	})
}

func (s *Service) Confirm(ctx context.Context, actor Actor, id string) (*Detail, error) {
	return s.change(ctx, actor, id, actConfirm, func(t *txn) error {
		if err := t.requireRequester(); err != nil {
			return err
		}
		if err := t.event("confirmed", ""); err != nil {
			return err
		}
		return t.notify("request.closed", handlerOf(t), "")
	})
}

func (s *Service) Reopen(ctx context.Context, actor Actor, id, note string) (*Detail, error) {
	note, err := optionalText(note, "Lý do")
	if err != nil {
		return nil, err
	}
	return s.change(ctx, actor, id, actReopen, func(t *txn) error {
		if err := t.requireRequester(); err != nil {
			return err
		}
		t.req.ResolvedAt = nil
		if err := t.event("reopened", note); err != nil {
			return err
		}
		return t.notify("request.reopened", handlerOf(t), note)
	})
}

// CloseExpired closes requests resolved longer ago than maxAge and never confirmed.
func (s *Service) CloseExpired(ctx context.Context, maxAge time.Duration) (int, error) {
	ids, err := s.db.ListExpiredResolved(ctx, time.Now().Add(-maxAge))
	if err != nil {
		return 0, err
	}
	closed := 0
	for _, id := range ids {
		err := s.closeExpired(ctx, id, maxAge)
		if err == errStateChanged { // confirmed or reopened meanwhile
			continue
		}
		if err != nil {
			return closed, err
		}
		closed++
	}
	return closed, nil
}

func (s *Service) closeExpired(ctx context.Context, id string, maxAge time.Duration) error {
	_, err := s.changeAsSystem(ctx, id, actConfirm, func(t *txn) error {
		// Reopened and resolved again since the list was read: the wait starts over.
		if t.req.ResolvedAt == nil || time.Since(*t.req.ResolvedAt) < maxAge {
			return errStateChanged
		}
		if err := t.systemEvent("auto_closed", ""); err != nil {
			return err
		}
		return t.notify("request.closed", append(handlerOf(t), t.req.RequesterID), "")
	})
	return err
}

func handlerOf(t *txn) []string {
	if id := deref(t.req.HandlerID); id != "" {
		return []string{id}
	}
	return nil
}
