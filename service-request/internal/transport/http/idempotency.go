package http

import (
	"crypto/sha256"
	"encoding/hex"
	"time"

	"service-request/gen/db"
	"service-request/internal/apperr"
	"service-request/internal/database"

	"github.com/gofiber/fiber/v3"
)

const (
	headerIdempotencyKey = "Idempotency-Key"
	maxKeyLength         = 200
	// A call that has not answered by now died with its process.
	abandonedAfter = time.Minute
)

// idempotent answers a repeated Idempotency-Key with the first successful
// response. Failed calls free the key, so the caller can try again.
func (s *Server) idempotent(c fiber.Ctx) error {
	key := string([]byte(c.Get(headerIdempotencyKey)))
	if key == "" {
		return c.Next()
	}
	if len(key) > maxKeyLength {
		return apperr.Invalid("Idempotency-Key dài tối đa %d ký tự", maxKeyLength)
	}
	ctx, userID := c.Context(), actorOf(c).ID
	sum := sha256.New()
	sum.Write([]byte(c.Method() + " " + c.Path() + "\n"))
	sum.Write(c.Body())
	hash := hex.EncodeToString(sum.Sum(nil))

	for attempt := 0; ; attempt++ {
		n, err := s.db.ReserveIdempotencyKey(ctx, db.ReserveIdempotencyKeyParams{UserID: userID, Key: key, RequestHash: hash})
		if err != nil {
			return err
		}
		if n == 1 {
			break
		}
		saved, err := s.db.GetIdempotencyKey(ctx, db.GetIdempotencyKeyParams{UserID: userID, Key: key})
		if err != nil && !database.IsNotFound(err) {
			return err
		}
		if err == nil {
			if saved.RequestHash != hash {
				return apperr.Invalid("Idempotency-Key đã dùng cho một thao tác khác")
			}
			if saved.Response != nil {
				c.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSONCharsetUTF8)
				return c.Send(saved.Response)
			}
			if time.Since(saved.CreatedAt) < abandonedAfter {
				return apperr.Conflict("Thao tác trước với cùng Idempotency-Key đang chạy")
			}
			if err := s.releaseKey(c, userID, key); err != nil {
				return err
			}
		}
		if attempt == 2 {
			return apperr.Conflict("Thao tác trước với cùng Idempotency-Key đang chạy")
		}
	}

	if err := c.Next(); err != nil {
		if releaseErr := s.releaseKey(c, userID, key); releaseErr != nil {
			s.logger.ErrorContext(ctx, "release idempotency key", "error", releaseErr)
		}
		return err
	}
	// The operation is done; failing to remember it must not turn it into an error.
	if err := s.db.SaveIdempotentResponse(ctx, db.SaveIdempotentResponseParams{
		UserID: userID, Key: key, Response: append([]byte(nil), c.Response().Body()...),
	}); err != nil {
		s.logger.ErrorContext(ctx, "save idempotent response", "error", err)
	}
	return nil
}

func (s *Server) releaseKey(c fiber.Ctx, userID, key string) error {
	return s.db.ReleaseIdempotencyKey(c.Context(), db.ReleaseIdempotencyKeyParams{UserID: userID, Key: key})
}
