// Package settings holds the choices that Super Admins make for the whole platform.
package settings

import (
	"context"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"instantevent/internal/modules/audit"
	"instantevent/internal/platform/database"
	"instantevent/internal/platform/httpx"
	"instantevent/internal/platform/i18n"
)

type Settings struct {
	ID bool `json:"-" gorm:"primaryKey"`
	// SupportEmail is shown to customers and receives plan requests.
	SupportEmail string `json:"support_email" validate:"omitempty,email,max=254"`
	// RegistrationsOpen lets anyone create an account. Invited people always can.
	RegistrationsOpen bool `json:"registrations_open"`
	// Announcement is shown to every signed-in user, for example before maintenance.
	Announcement i18n.Text `json:"announcement" validate:"loc=300"`
	UpdatedAt    time.Time `json:"-"`
}

func (Settings) TableName() string { return "platform_settings" }

type Service struct {
	db    *gorm.DB
	tx    *database.TxManager
	audit *audit.Recorder
}

func NewService(db *gorm.DB, tx *database.TxManager, a *audit.Recorder) *Service {
	return &Service{db: db, tx: tx, audit: a}
}

func (s *Service) Get(ctx context.Context) (Settings, error) {
	var out Settings
	err := database.Conn(ctx, s.db).Take(&out).Error
	return out, err
}

func (s *Service) Save(ctx context.Context, in Settings) (Settings, error) {
	in.ID, in.SupportEmail, in.Announcement, in.UpdatedAt = true, strings.TrimSpace(in.SupportEmail), in.Announcement.Clean(), time.Now().UTC()
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := database.Conn(ctx, s.db).Save(&in).Error; err != nil {
			return err
		}
		return s.audit.Record(ctx, audit.Entry{Action: "settings.updated", TargetType: "settings", Metadata: map[string]any{"settings": in}})
	})
	return in, err
}

type Handler struct{ service *Service }

func NewHandler(s *Service) *Handler { return &Handler{service: s} }

func (h *Handler) Register(public, admin gin.IRoutes) {
	public.GET("/settings", httpx.Handle(h.get))
	admin.PUT("/settings", httpx.Handle(h.save))
}

// @Summary  Get the public settings of the platform
// @Tags     Public
// @Success  200 {object} httpx.Data[Settings]
// @Router   /settings [get]
func (h *Handler) get(c *gin.Context) error {
	out, err := h.service.Get(c.Request.Context())
	if err != nil {
		return err
	}
	return httpx.OK(c, out)
}

// @Summary  Replace the settings of the platform
// @Tags     Admin
// @Security Session
// @Param    body body Settings true "Settings"
// @Success  200 {object} httpx.Data[Settings]
// @Failure  422 {object} httpx.ErrorBody
// @Router   /admin/settings [put]
func (h *Handler) save(c *gin.Context) error {
	var in Settings
	if err := httpx.BindJSON(c, &in); err != nil {
		return err
	}
	out, err := h.service.Save(c.Request.Context(), in)
	if err != nil {
		return err
	}
	return httpx.OK(c, out)
}
