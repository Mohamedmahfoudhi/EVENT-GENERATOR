package auth

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"instantevent/internal/platform/database"
	"instantevent/internal/platform/httpx"
	"instantevent/internal/platform/identity"
)

type Handler struct {
	service *Service
	cookies cookies
}

func NewHandler(s *Service, secure bool) *Handler {
	c := cookies{name: "ie_session", secure: secure, maxAge: int(s.cfg.AbsoluteTTL.Seconds())}
	if secure {
		c.name = "__Host-ie_session"
	}
	return &Handler{service: s, cookies: c}
}

type cookies struct {
	name   string
	secure bool
	maxAge int
}

func (k cookies) write(c *gin.Context, value string, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{Name: k.name, Value: value, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: k.secure, SameSite: http.SameSiteLaxMode})
}

// RegisterPublic adds the routes that work without a session.
func (h *Handler) RegisterPublic(r gin.IRoutes) {
	r.POST("/auth/register", httpx.Handle(h.register))
	r.POST("/auth/verify-email", httpx.Handle(h.verifyEmail))
	r.POST("/auth/resend-verification", httpx.Handle(h.resendVerification))
	r.POST("/auth/login", httpx.Handle(h.login))
	r.POST("/auth/forgot-password", httpx.Handle(h.forgotPassword))
	r.POST("/auth/reset-password", httpx.Handle(h.resetPassword))
}

// RegisterPrivate adds the routes that require a session.
func (h *Handler) RegisterPrivate(r gin.IRoutes) {
	r.POST("/auth/logout", httpx.Handle(h.logout))
	r.GET("/auth/me", httpx.Handle(h.me))
	r.POST("/users/me/password", httpx.Handle(h.changePassword))
}

// Authenticate requires a valid session cookie.
func (h *Handler) Authenticate() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie(h.cookies.name)
		if err != nil || token == "" {
			httpx.Fail(c, httpx.ErrUnauthenticated)
			return
		}
		p, err := h.service.Authenticate(c.Request.Context(), token)
		if errors.Is(err, database.ErrNotFound) {
			h.cookies.write(c, "", -1)
			err = httpx.ErrUnauthenticated
		}
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		c.Request = c.Request.WithContext(identity.WithPrincipal(c.Request.Context(), p))
		c.Next()
	}
}

// RequireSuperAdmin answers 404, so that the admin API is not advertised.
func RequireSuperAdmin(c *gin.Context) {
	if p, ok := identity.PrincipalFrom(c.Request.Context()); !ok || !p.IsSuperAdmin {
		httpx.Fail(c, httpx.ErrNotFound)
		return
	}
	c.Next()
}

// @Summary		Create an account
// @Description	Answers 202 when an email must be confirmed, 201 when an invitation already proves the address.
// @Tags			Auth
// @Param			body	body		RegisterRequest	true	"Account"
// @Success		201		{object}	httpx.Data[RegisterResponse]
// @Success		202		{object}	httpx.Data[RegisterResponse]
// @Failure		400		{object}	httpx.ErrorBody
// @Failure		409		{object}	httpx.ErrorBody
// @Failure		422		{object}	httpx.ErrorBody
// @Failure		429		{object}	httpx.ErrorBody
// @Router			/auth/register [post]
func (h *Handler) register(c *gin.Context) error {
	var in RegisterRequest
	if err := httpx.BindJSON(c, &in); err != nil {
		return err
	}
	out, err := h.service.Register(c.Request.Context(), in)
	if err != nil {
		return err
	}
	status := http.StatusAccepted
	if out.Status == statusActive {
		status = http.StatusCreated
	}
	c.JSON(status, httpx.Data[RegisterResponse]{Data: out})
	return nil
}

// @Summary	Confirm an email address
// @Tags		Auth
// @Param		body	body	TokenRequest	true	"Token from the email"
// @Success	204
// @Failure	400	{object}	httpx.ErrorBody
// @Router		/auth/verify-email [post]
func (h *Handler) verifyEmail(c *gin.Context) error {
	var in TokenRequest
	if err := httpx.BindJSON(c, &in); err != nil {
		return err
	}
	if err := h.service.VerifyEmail(c.Request.Context(), in.Token); err != nil {
		return err
	}
	return httpx.NoContent(c)
}

// @Summary	Send the confirmation email again
// @Tags		Auth
// @Param		body	body	EmailRequest	true	"Address"
// @Success	202
// @Failure	429	{object}	httpx.ErrorBody
// @Router		/auth/resend-verification [post]
func (h *Handler) resendVerification(c *gin.Context) error {
	var in EmailRequest
	if err := httpx.BindJSON(c, &in); err != nil {
		return err
	}
	if err := h.service.ResendVerification(c.Request.Context(), in.Email); err != nil {
		return err
	}
	c.Status(http.StatusAccepted)
	return nil
}

// @Summary		Sign in
// @Description	Sets an HttpOnly session cookie.
// @Tags			Auth
// @Param			body	body	LoginRequest	true	"Credentials"
// @Success		204
// @Failure		401	{object}	httpx.ErrorBody
// @Failure		403	{object}	httpx.ErrorBody
// @Failure		429	{object}	httpx.ErrorBody
// @Router			/auth/login [post]
func (h *Handler) login(c *gin.Context) error {
	var in LoginRequest
	if err := httpx.BindJSON(c, &in); err != nil {
		return err
	}
	token, err := h.service.Login(c.Request.Context(), in)
	if err != nil {
		return err
	}
	h.cookies.write(c, token, h.cookies.maxAge)
	return httpx.NoContent(c)
}

// @Summary	Ask for a password reset email
// @Tags		Auth
// @Param		body	body	EmailRequest	true	"Address"
// @Success	202
// @Failure	429	{object}	httpx.ErrorBody
// @Router		/auth/forgot-password [post]
func (h *Handler) forgotPassword(c *gin.Context) error {
	var in EmailRequest
	if err := httpx.BindJSON(c, &in); err != nil {
		return err
	}
	if err := h.service.ForgotPassword(c.Request.Context(), in.Email); err != nil {
		return err
	}
	c.Status(http.StatusAccepted)
	return nil
}

// @Summary	Choose a new password
// @Tags		Auth
// @Param		body	body	ResetPasswordRequest	true	"Token and new password"
// @Success	204
// @Failure	400	{object}	httpx.ErrorBody
// @Failure	422	{object}	httpx.ErrorBody
// @Router		/auth/reset-password [post]
func (h *Handler) resetPassword(c *gin.Context) error {
	var in ResetPasswordRequest
	if err := httpx.BindJSON(c, &in); err != nil {
		return err
	}
	if err := h.service.ResetPassword(c.Request.Context(), in); err != nil {
		return err
	}
	return httpx.NoContent(c)
}

// @Summary	Sign out
// @Tags		Auth
// @Security	Session
// @Success	204
// @Failure	401	{object}	httpx.ErrorBody
// @Router		/auth/logout [post]
func (h *Handler) logout(c *gin.Context) error {
	p, _ := identity.PrincipalFrom(c.Request.Context())
	if err := h.service.Logout(c.Request.Context(), p); err != nil {
		return err
	}
	h.cookies.write(c, "", -1)
	return httpx.NoContent(c)
}

// @Summary	Get the signed-in user and their organizations
// @Tags		Auth
// @Security	Session
// @Success	200	{object}	httpx.Data[MeResponse]
// @Failure	401	{object}	httpx.ErrorBody
// @Router		/auth/me [get]
func (h *Handler) me(c *gin.Context) error {
	p, _ := identity.PrincipalFrom(c.Request.Context())
	me, err := h.service.Me(c.Request.Context(), p.UserID)
	if err != nil {
		return err
	}
	return httpx.OK(c, me)
}

// @Summary		Change my password
// @Description	Signs out every other session.
// @Tags			Users
// @Security		Session
// @Param			body	body	ChangePasswordRequest	true	"Passwords"
// @Success		204
// @Failure		422	{object}	httpx.ErrorBody
// @Failure		429	{object}	httpx.ErrorBody
// @Router			/users/me/password [post]
func (h *Handler) changePassword(c *gin.Context) error {
	var in ChangePasswordRequest
	if err := httpx.BindJSON(c, &in); err != nil {
		return err
	}
	p, _ := identity.PrincipalFrom(c.Request.Context())
	if err := h.service.ChangePassword(c.Request.Context(), p, in); err != nil {
		return err
	}
	return httpx.NoContent(c)
}
