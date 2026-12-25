// Package audit records who changed what. Entries join the caller's transaction.
package audit

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"instantevent/internal/platform/database"
	"instantevent/internal/platform/identity"
)

type Entry struct {
	OrganizationID uuid.UUID
	// ActorID defaults to the signed-in user.
	ActorID    uuid.UUID
	Action     string
	TargetType string
	TargetID   uuid.UUID
	Metadata   map[string]any
}

type Log struct {
	ID             uuid.UUID
	OrganizationID *uuid.UUID
	ActorID        *uuid.UUID
	Action         string
	TargetType     string
	TargetID       *uuid.UUID
	Metadata       string `gorm:"type:jsonb"`
	IP             string
	CreatedAt      time.Time
}

func (Log) TableName() string { return "audit_logs" }

type Recorder struct{ db *gorm.DB }

func NewRecorder(db *gorm.DB) *Recorder { return &Recorder{db: db} }

func (r *Recorder) Record(ctx context.Context, e Entry) error {
	if e.ActorID == uuid.Nil {
		if p, ok := identity.PrincipalFrom(ctx); ok {
			e.ActorID = p.UserID
		}
	}
	meta := []byte("{}")
	if len(e.Metadata) > 0 {
		var err error
		if meta, err = json.Marshal(e.Metadata); err != nil {
			return fmt.Errorf("encode audit metadata: %w", err)
		}
	}
	row := Log{
		ID: database.NewID(), OrganizationID: optional(e.OrganizationID), ActorID: optional(e.ActorID),
		Action: e.Action, TargetType: e.TargetType, TargetID: optional(e.TargetID),
		Metadata: string(meta), IP: identity.RequestFrom(ctx).IP,
	}
	if err := database.Conn(ctx, r.db).Create(&row).Error; err != nil {
		return fmt.Errorf("record audit log: %w", err)
	}
	return nil
}

func optional(id uuid.UUID) *uuid.UUID {
	if id == uuid.Nil {
		return nil
	}
	return &id
}
