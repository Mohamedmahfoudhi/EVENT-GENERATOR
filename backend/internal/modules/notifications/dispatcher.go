// Package notifications renders transactional emails and sends them from background jobs.
package notifications

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/hibiken/asynq"
)

const TaskSendEmail = "notifications:send_email"

type Template string

const (
	VerifyEmail   Template = "verify_email"
	AccountExists Template = "account_exists"
	ResetPassword Template = "reset_password"
	Invitation    Template = "invitation"
	PlanActivated Template = "plan_activated"
	PlanDeclined  Template = "plan_declined"
	PlanRequested Template = "plan_requested"
)

// Email is the job payload. Path is relative to the application URL.
type Email struct {
	To       string            `json:"to"`
	Locale   string            `json:"locale"`
	Template Template          `json:"template"`
	Path     string            `json:"path"`
	Data     map[string]string `json:"data,omitempty"`

	Details  []Detail  `json:"details,omitempty"`
	Pictures []Picture `json:"pictures,omitempty"`
}

// Detail is a line of facts. Label is a key of the texts, and lines without a value are left out.
type Detail struct{ Label, Value string }

// Picture is an image shown in the email, such as the QR code of a ticket.
type Picture struct {
	ID             string
	PNG            []byte
	Title, Caption string
}

// Dispatcher queues emails. Call it after the transaction has committed.
type Dispatcher interface {
	Dispatch(ctx context.Context, e Email) error
}

type AsynqDispatcher struct{ client *asynq.Client }

func NewAsynqDispatcher(c *asynq.Client) *AsynqDispatcher { return &AsynqDispatcher{client: c} }

func (d *AsynqDispatcher) Dispatch(ctx context.Context, e Email) error {
	payload, err := json.Marshal(e)
	if err != nil {
		return fmt.Errorf("encode email job: %w", err)
	}
	_, err = d.client.EnqueueContext(ctx, asynq.NewTask(TaskSendEmail, payload),
		asynq.MaxRetry(8), asynq.Timeout(30*time.Second))
	if err != nil {
		return fmt.Errorf("queue email: %w", err)
	}
	return nil
}
