package notifications

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/hibiken/asynq"

	"instantevent/internal/platform/mailer"
)

// EmailHandler consumes TaskSendEmail jobs.
type EmailHandler struct {
	renderer *Renderer
	mailer   mailer.Mailer
}

func NewEmailHandler(r *Renderer, m mailer.Mailer) *EmailHandler {
	return &EmailHandler{renderer: r, mailer: m}
}

func (h *EmailHandler) ProcessTask(ctx context.Context, t *asynq.Task) error {
	var e Email
	if err := json.Unmarshal(t.Payload(), &e); err != nil {
		return fmt.Errorf("decode email job: %v: %w", err, asynq.SkipRetry)
	}
	msg, err := h.renderer.Render(e)
	if err != nil {
		return fmt.Errorf("render email: %v: %w", err, asynq.SkipRetry)
	}
	if err := h.mailer.Send(ctx, msg); err != nil {
		return err
	}
	slog.InfoContext(ctx, "email sent", "template", e.Template)
	return nil
}
