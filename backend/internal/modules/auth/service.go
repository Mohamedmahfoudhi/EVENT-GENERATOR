package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"

	"instantevent/internal/modules/audit"
	"instantevent/internal/modules/notifications"
	"instantevent/internal/modules/settings"
	"instantevent/internal/modules/users"
	"instantevent/internal/platform/config"
	"instantevent/internal/platform/database"
	"instantevent/internal/platform/httpx"
	"instantevent/internal/platform/identity"
	"instantevent/internal/platform/ratelimit"
	"instantevent/internal/platform/security"
)

const (
	verifyTTL = 24 * time.Hour
	resetTTL  = time.Hour
	// touchEvery limits how often last_seen_at is written.
	touchEvery = 5 * time.Minute

	statusActive               = "active"
	statusVerificationRequired = "verification_required"
)

var (
	errInvalidCredentials = httpx.NewError(http.StatusUnauthorized, "invalid_credentials", "The email address or password is wrong.")
	errEmailNotVerified   = httpx.Forbidden("email_not_verified", "Confirm your email address before signing in.")
	errAccountDisabled    = httpx.Forbidden("account_disabled", "This account is disabled.")
	errInvalidToken       = httpx.BadRequest("invalid_token", "This link is invalid or has expired.")
	errInvalidInvitation  = httpx.BadRequest("invalid_invitation", "This invitation is invalid, expired or meant for another address.")
	errSignUpClosed       = httpx.Forbidden("sign_up_closed", "New accounts are closed for the moment.")
	errEmailTaken         = httpx.Conflict("email_taken", "An account already uses this address.")

	loginByEmail = ratelimit.Rule{Name: "login-email", Limit: 10, Window: 15 * time.Minute}
	mailByEmail  = ratelimit.Rule{Name: "mail-email", Limit: 5, Window: time.Hour}
	passwordByID = ratelimit.Rule{Name: "password-user", Limit: 10, Window: 15 * time.Minute}
)

// Invitations tells whether an invitation token is usable and which address received it.
type Invitations interface {
	InvitedEmail(ctx context.Context, token string) (string, error)
}

// Memberships lists the organizations of a user.
type Memberships interface {
	ForUser(ctx context.Context, userID uuid.UUID) ([]Membership, error)
}

type Service struct {
	repo        *Repository
	users       *users.Repository
	tx          *database.TxManager
	audit       *audit.Recorder
	mail        notifications.Dispatcher
	limiter     *ratelimit.Limiter
	invitations Invitations
	memberships Memberships
	settings    *settings.Service
	cfg         config.Session
	dummyHash   string
	now         func() time.Time
}

type Deps struct {
	Repo        *Repository
	Users       *users.Repository
	Tx          *database.TxManager
	Audit       *audit.Recorder
	Mail        notifications.Dispatcher
	Limiter     *ratelimit.Limiter
	Invitations Invitations
	Memberships Memberships
	Settings    *settings.Service
	Config      config.Session
}

func NewService(d Deps) (*Service, error) {
	dummy, err := security.HashPassword("no account uses this password")
	if err != nil {
		return nil, err
	}
	return &Service{
		repo: d.Repo, users: d.Users, tx: d.Tx, audit: d.Audit, mail: d.Mail, limiter: d.Limiter,
		invitations: d.Invitations, memberships: d.Memberships, settings: d.Settings, cfg: d.Config, dummyHash: dummy,
		now: func() time.Time { return time.Now().UTC() },
	}, nil
}

// Register creates an account. Unless an invitation proves the address, the answer is the same
// whether or not the address already has an account.
func (s *Service) Register(ctx context.Context, in RegisterRequest) (RegisterResponse, error) {
	email := users.NormalizeEmail(in.Email)
	if strings.EqualFold(in.Password, email) {
		return RegisterResponse{}, httpx.Invalid(httpx.FieldError{Field: "password", Code: "password_is_email"})
	}
	if err := s.limit(ctx, mailByEmail, email); err != nil {
		return RegisterResponse{}, err
	}
	invited := in.InvitationToken != ""
	if !invited {
		set, err := s.settings.Get(ctx)
		if err != nil {
			return RegisterResponse{}, err
		}
		if !set.RegistrationsOpen {
			return RegisterResponse{}, errSignUpClosed
		}
	}
	if invited {
		to, err := s.invitations.InvitedEmail(ctx, in.InvitationToken)
		if errors.Is(err, database.ErrNotFound) || (err == nil && to != email) {
			return RegisterResponse{}, errInvalidInvitation
		}
		if err != nil {
			return RegisterResponse{}, err
		}
	}
	// Hash before looking the address up, so that timing does not reveal existing accounts.
	hash, err := security.HashPassword(in.Password)
	if err != nil {
		return RegisterResponse{}, err
	}
	user := users.User{
		ID: database.NewID(), Email: email, PasswordHash: hash, FullName: strings.TrimSpace(in.FullName),
		Locale: in.Locale, Status: users.StatusActive,
	}
	if invited {
		now := s.now()
		user.EmailVerifiedAt = &now
	}

	var mail notifications.Email
	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		existing, err := s.users.ByEmail(ctx, email)
		switch {
		case errors.Is(err, database.ErrNotFound):
			if err := s.users.Create(ctx, &user); err != nil {
				return err
			}
		case err != nil:
			return err
		case existing.Verified():
			mail = notifications.Email{To: existing.Email, Locale: existing.Locale, Template: notifications.AccountExists,
				Path: "/login", Data: map[string]string{"name": existing.FullName}}
			return nil
		default:
			// The address was never confirmed. The latest registration wins, so that nobody can
			// reserve someone else's address with a password they chose.
			user.ID = existing.ID
			replaced, err := s.users.ReplaceUnverified(ctx, user)
			if err != nil {
				return err
			}
			if !replaced {
				return errEmailTaken
			}
		}
		if err := s.audit.Record(ctx, audit.Entry{ActorID: user.ID, Action: "user.registered", TargetType: "user", TargetID: user.ID}); err != nil {
			return err
		}
		if invited {
			return nil
		}
		mail, err = s.issueToken(ctx, user, purposeVerify)
		return err
	})
	if database.IsUniqueViolation(err, users.EmailConstraint) {
		err = errEmailTaken // two simultaneous registrations
	}
	if err != nil {
		return RegisterResponse{}, err
	}
	if invited {
		if mail.Template == notifications.AccountExists {
			return RegisterResponse{}, errEmailTaken
		}
		return RegisterResponse{Status: statusActive}, nil
	}
	if err := s.mail.Dispatch(ctx, mail); err != nil {
		return RegisterResponse{}, err
	}
	return RegisterResponse{Status: statusVerificationRequired}, nil
}

func (s *Service) VerifyEmail(ctx context.Context, token string) error {
	return s.tx.WithinTx(ctx, func(ctx context.Context) error {
		t, err := s.consume(ctx, purposeVerify, token)
		if err != nil {
			return err
		}
		if err := s.users.MarkVerified(ctx, t.UserID, s.now()); err != nil {
			return err
		}
		return s.audit.Record(ctx, audit.Entry{ActorID: t.UserID, Action: "user.email_verified", TargetType: "user", TargetID: t.UserID})
	})
}

// ResendVerification does nothing, silently, for unknown or already verified addresses.
func (s *Service) ResendVerification(ctx context.Context, email string) error {
	return s.mailToken(ctx, email, purposeVerify, func(u users.User) bool { return !u.Verified() })
}

// ForgotPassword does nothing, silently, for unknown addresses.
func (s *Service) ForgotPassword(ctx context.Context, email string) error {
	return s.mailToken(ctx, email, purposeReset, func(u users.User) bool { return u.Status == users.StatusActive })
}

func (s *Service) mailToken(ctx context.Context, email string, purpose tokenPurpose, eligible func(users.User) bool) error {
	email = users.NormalizeEmail(email)
	if err := s.limit(ctx, mailByEmail, email); err != nil {
		return err
	}
	u, err := s.users.ByEmail(ctx, email)
	if errors.Is(err, database.ErrNotFound) || (err == nil && !eligible(u)) {
		return nil
	}
	if err != nil {
		return err
	}
	var mail notifications.Email
	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		mail, err = s.issueToken(ctx, u, purpose)
		return err
	})
	if err != nil {
		return err
	}
	return s.mail.Dispatch(ctx, mail)
}

// ResetPassword also ends every session, and confirms the address since the link was received there.
func (s *Service) ResetPassword(ctx context.Context, in ResetPasswordRequest) error {
	hash, err := security.HashPassword(in.Password)
	if err != nil {
		return err
	}
	return s.tx.WithinTx(ctx, func(ctx context.Context) error {
		t, err := s.consume(ctx, purposeReset, in.Token)
		if err != nil {
			return err
		}
		if err := s.users.SetPassword(ctx, t.UserID, hash); err != nil {
			return err
		}
		if err := s.users.MarkVerified(ctx, t.UserID, s.now()); err != nil {
			return err
		}
		if err := s.repo.deleteUserSessions(ctx, t.UserID, uuid.Nil); err != nil {
			return err
		}
		return s.audit.Record(ctx, audit.Entry{ActorID: t.UserID, Action: "user.password_reset", TargetType: "user", TargetID: t.UserID})
	})
}

// ChangePassword keeps the current session and ends the others.
func (s *Service) ChangePassword(ctx context.Context, p identity.Principal, in ChangePasswordRequest) error {
	if err := s.limit(ctx, passwordByID, p.UserID.String()); err != nil {
		return err
	}
	u, err := s.users.ByID(ctx, p.UserID)
	if err != nil {
		return err
	}
	ok, err := security.VerifyPassword(in.CurrentPassword, u.PasswordHash)
	if err != nil {
		return err
	}
	if !ok {
		return httpx.Invalid(httpx.FieldError{Field: "current_password", Code: "wrong_password"})
	}
	hash, err := security.HashPassword(in.NewPassword)
	if err != nil {
		return err
	}
	return s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.users.SetPassword(ctx, u.ID, hash); err != nil {
			return err
		}
		if err := s.repo.deleteUserSessions(ctx, u.ID, p.SessionID); err != nil {
			return err
		}
		return s.audit.Record(ctx, audit.Entry{Action: "user.password_changed", TargetType: "user", TargetID: u.ID})
	})
}

// Login returns the session token to put in the cookie.
func (s *Service) Login(ctx context.Context, in LoginRequest) (string, error) {
	email := users.NormalizeEmail(in.Email)
	if err := s.limit(ctx, loginByEmail, email); err != nil {
		return "", err
	}
	u, err := s.users.ByEmail(ctx, email)
	found := err == nil
	if err != nil && !errors.Is(err, database.ErrNotFound) {
		return "", err
	}
	hash := s.dummyHash
	if found {
		hash = u.PasswordHash
	}
	ok, err := security.VerifyPassword(in.Password, hash)
	if err != nil {
		return "", err
	}
	// The account state is only revealed to someone who knows the password.
	switch {
	case !found || !ok:
		return "", errInvalidCredentials
	case u.Status != users.StatusActive:
		return "", errAccountDisabled
	case !u.Verified():
		return "", errEmailNotVerified
	}

	token, tokenHash, err := security.NewToken()
	if err != nil {
		return "", err
	}
	req, now := identity.RequestFrom(ctx), s.now()
	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		session := Session{ID: database.NewID(), UserID: u.ID, TokenHash: tokenHash, IP: req.IP, UserAgent: req.UserAgent,
			CreatedAt: now, LastSeenAt: now, ExpiresAt: now.Add(s.cfg.AbsoluteTTL)}
		if err := s.repo.createSession(ctx, &session); err != nil {
			return err
		}
		if err := s.users.MarkLogin(ctx, u.ID, now); err != nil {
			return err
		}
		return s.audit.Record(ctx, audit.Entry{ActorID: u.ID, Action: "user.logged_in", TargetType: "session", TargetID: session.ID})
	})
	if err != nil {
		return "", err
	}
	if err := s.limiter.Reset(ctx, loginByEmail, email); err != nil {
		slog.WarnContext(ctx, "login limit not reset", "error", err) // the login itself succeeded
	}
	return token, nil
}

func (s *Service) Logout(ctx context.Context, p identity.Principal) error {
	return s.repo.deleteSession(ctx, p.SessionID)
}

// Authenticate resolves a session token. It returns database.ErrNotFound for a dead session.
func (s *Service) Authenticate(ctx context.Context, token string) (identity.Principal, error) {
	now := s.now()
	row, err := s.repo.activeSession(ctx, security.HashToken(token), now, now.Add(-s.cfg.IdleTTL))
	if err != nil {
		return identity.Principal{}, err
	}
	if now.Sub(row.LastSeenAt) > touchEvery {
		if err := s.repo.touchSession(ctx, row.SessionID, now); err != nil {
			return identity.Principal{}, err
		}
	}
	return row.Principal, nil
}

func (s *Service) Me(ctx context.Context, userID uuid.UUID) (MeResponse, error) {
	u, err := s.users.ByID(ctx, userID)
	if err != nil {
		return MeResponse{}, err
	}
	orgs, err := s.memberships.ForUser(ctx, userID)
	if err != nil {
		return MeResponse{}, err
	}
	return MeResponse{User: users.NewResponse(u), Organizations: orgs}, nil
}

// EndSessions signs a user out everywhere.
func (s *Service) EndSessions(ctx context.Context, userID uuid.UUID) error {
	return s.repo.deleteUserSessions(ctx, userID, uuid.Nil)
}

func (s *Service) consume(ctx context.Context, purpose tokenPurpose, token string) (userToken, error) {
	t, err := s.repo.consumeToken(ctx, purpose, security.HashToken(token), s.now())
	if errors.Is(err, database.ErrNotFound) {
		return t, errInvalidToken
	}
	return t, err
}

// issueToken stores a one-time token and returns the email that carries it.
func (s *Service) issueToken(ctx context.Context, u users.User, purpose tokenPurpose) (notifications.Email, error) {
	token, hash, err := security.NewToken()
	if err != nil {
		return notifications.Email{}, err
	}
	ttl, tpl, path := verifyTTL, notifications.VerifyEmail, "/verify-email"
	if purpose == purposeReset {
		ttl, tpl, path = resetTTL, notifications.ResetPassword, "/reset-password"
	}
	now := s.now()
	err = s.repo.replaceToken(ctx, &userToken{ID: database.NewID(), UserID: u.ID, Purpose: purpose, TokenHash: hash,
		CreatedAt: now, ExpiresAt: now.Add(ttl)})
	return notifications.Email{To: u.Email, Locale: u.Locale, Template: tpl,
		Path: path + "?token=" + url.QueryEscape(token), Data: map[string]string{"name": u.FullName}}, err
}

// limit refuses the request when Redis is down, because brute force must stay bounded.
func (s *Service) limit(ctx context.Context, rule ratelimit.Rule, subject string) error {
	ok, retry, err := s.limiter.Allow(ctx, rule, subject)
	if err != nil {
		return fmt.Errorf("%w: %v", httpx.ErrUnavailable, err)
	}
	if !ok {
		return httpx.TooManyRequests(retry)
	}
	return nil
}
