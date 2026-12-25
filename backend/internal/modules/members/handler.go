package members

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"instantevent/internal/modules/rbac"
	"instantevent/internal/platform/httpx"
)

type Handler struct{ service *Service }

func NewHandler(s *Service) *Handler { return &Handler{service: s} }

// RegisterPublic adds the invitation preview, which works without a session.
func (h *Handler) RegisterPublic(r gin.IRoutes) {
	r.POST("/invitations/lookup", httpx.Handle(h.preview))
}

// Register takes a signed-in group, and a group that also verified the membership.
func (h *Handler) Register(private, org gin.IRoutes, g *rbac.Guard) {
	private.POST("/invitations/accept", httpx.Handle(h.accept))
	org.GET("/members", g.Require(rbac.MembersView), httpx.Handle(h.list))
	org.PATCH("/members/:memberId", g.Require(rbac.MembersManage), httpx.Handle(h.changeRole))
	org.DELETE("/members/:memberId", g.Require(rbac.MembersManage), httpx.Handle(h.remove))
	org.DELETE("/membership", httpx.Handle(h.leave)) // every member may leave
	org.GET("/invitations", g.Require(rbac.MembersManage), httpx.Handle(h.listInvitations))
	org.POST("/invitations", g.Require(rbac.MembersManage), httpx.Handle(h.invite))
	org.POST("/invitations/:invitationId/resend", g.Require(rbac.MembersManage), httpx.Handle(h.resend))
	org.DELETE("/invitations/:invitationId", g.Require(rbac.MembersManage), httpx.Handle(h.revoke))
}

// @Summary	List team members
// @Tags		Members
// @Security	Session
// @Param		orgId		path		string	true	"Organization ID"
// @Param		page		query		int		false	"Page"
// @Param		per_page	query		int		false	"Page size, 100 at most"
// @Success	200			{object}	httpx.Page[MemberResponse]
// @Failure	403			{object}	httpx.ErrorBody
// @Failure	404			{object}	httpx.ErrorBody
// @Router		/organizations/{orgId}/members [get]
func (h *Handler) list(c *gin.Context) error {
	p, err := httpx.BindPagination(c)
	if err != nil {
		return err
	}
	list, total, err := h.service.List(c.Request.Context(), rbac.AccessFrom(c).OrganizationID, p)
	if err != nil {
		return err
	}
	return httpx.List(c, list, p, total)
}

// @Summary	Change a member's role
// @Tags		Members
// @Security	Session
// @Param		orgId		path		string				true	"Organization ID"
// @Param		memberId	path		string				true	"Member ID"
// @Param		body		body		ChangeRoleRequest	true	"Role"
// @Success	200			{object}	httpx.Data[MemberResponse]
// @Failure	403			{object}	httpx.ErrorBody
// @Failure	404			{object}	httpx.ErrorBody
// @Failure	409			{object}	httpx.ErrorBody
// @Router		/organizations/{orgId}/members/{memberId} [patch]
func (h *Handler) changeRole(c *gin.Context) error {
	id, err := httpx.PathID(c, "memberId")
	if err != nil {
		return err
	}
	var in ChangeRoleRequest
	if err := httpx.BindJSON(c, &in); err != nil {
		return err
	}
	m, err := h.service.ChangeRole(c.Request.Context(), rbac.AccessFrom(c).OrganizationID, id, in.Role)
	if err != nil {
		return err
	}
	return httpx.OK(c, m)
}

// @Summary	Remove a member
// @Tags		Members
// @Security	Session
// @Param		orgId		path	string	true	"Organization ID"
// @Param		memberId	path	string	true	"Member ID"
// @Success	204
// @Failure	403	{object}	httpx.ErrorBody
// @Failure	404	{object}	httpx.ErrorBody
// @Failure	409	{object}	httpx.ErrorBody
// @Router		/organizations/{orgId}/members/{memberId} [delete]
func (h *Handler) remove(c *gin.Context) error {
	id, err := httpx.PathID(c, "memberId")
	if err != nil {
		return err
	}
	if err := h.service.Remove(c.Request.Context(), rbac.AccessFrom(c).OrganizationID, id); err != nil {
		return err
	}
	return httpx.NoContent(c)
}

// @Summary	Leave the organization
// @Tags		Members
// @Security	Session
// @Param		orgId	path	string	true	"Organization ID"
// @Success	204
// @Failure	409	{object}	httpx.ErrorBody
// @Router		/organizations/{orgId}/membership [delete]
func (h *Handler) leave(c *gin.Context) error {
	a := rbac.AccessFrom(c)
	if err := h.service.Remove(c.Request.Context(), a.OrganizationID, a.MemberID); err != nil {
		return err
	}
	return httpx.NoContent(c)
}

// @Summary	List pending invitations
// @Tags		Members
// @Security	Session
// @Param		orgId	path		string	true	"Organization ID"
// @Success	200		{object}	httpx.Data[[]InvitationResponse]
// @Failure	403		{object}	httpx.ErrorBody
// @Router		/organizations/{orgId}/invitations [get]
func (h *Handler) listInvitations(c *gin.Context) error {
	list, err := h.service.Invitations(c.Request.Context(), rbac.AccessFrom(c).OrganizationID)
	if err != nil {
		return err
	}
	return httpx.OK(c, list)
}

// @Summary	Invite someone by email
// @Tags		Members
// @Security	Session
// @Param		orgId	path		string			true	"Organization ID"
// @Param		body	body		InviteRequest	true	"Invitation"
// @Success	201		{object}	httpx.Data[InvitationResponse]
// @Failure	403		{object}	httpx.ErrorBody
// @Failure	409		{object}	httpx.ErrorBody
// @Failure	422		{object}	httpx.ErrorBody
// @Failure	429		{object}	httpx.ErrorBody
// @Router		/organizations/{orgId}/invitations [post]
func (h *Handler) invite(c *gin.Context) error {
	var in InviteRequest
	if err := httpx.BindJSON(c, &in); err != nil {
		return err
	}
	inv, err := h.service.Invite(c.Request.Context(), rbac.AccessFrom(c).OrganizationID, in)
	if err != nil {
		return err
	}
	return httpx.Created(c, inv)
}

// @Summary		Send an invitation again
// @Description	The previous link stops working.
// @Tags			Members
// @Security		Session
// @Param			orgId			path	string	true	"Organization ID"
// @Param			invitationId	path	string	true	"Invitation ID"
// @Success		202
// @Failure		403	{object}	httpx.ErrorBody
// @Failure		404	{object}	httpx.ErrorBody
// @Router			/organizations/{orgId}/invitations/{invitationId}/resend [post]
func (h *Handler) resend(c *gin.Context) error {
	id, err := httpx.PathID(c, "invitationId")
	if err != nil {
		return err
	}
	if err := h.service.Resend(c.Request.Context(), rbac.AccessFrom(c).OrganizationID, id); err != nil {
		return err
	}
	c.Status(http.StatusAccepted)
	return nil
}

// @Summary	Cancel an invitation
// @Tags		Members
// @Security	Session
// @Param		orgId			path	string	true	"Organization ID"
// @Param		invitationId	path	string	true	"Invitation ID"
// @Success	204
// @Failure	403	{object}	httpx.ErrorBody
// @Failure	404	{object}	httpx.ErrorBody
// @Router		/organizations/{orgId}/invitations/{invitationId} [delete]
func (h *Handler) revoke(c *gin.Context) error {
	id, err := httpx.PathID(c, "invitationId")
	if err != nil {
		return err
	}
	if err := h.service.Revoke(c.Request.Context(), rbac.AccessFrom(c).OrganizationID, id); err != nil {
		return err
	}
	return httpx.NoContent(c)
}

// @Summary	Preview an invitation
// @Tags		Invitations
// @Param		body	body		InvitationTokenRequest	true	"Token from the email"
// @Success	200		{object}	httpx.Data[InvitationPreview]
// @Failure	404		{object}	httpx.ErrorBody
// @Router		/invitations/lookup [post]
func (h *Handler) preview(c *gin.Context) error {
	var in InvitationTokenRequest
	if err := httpx.BindJSON(c, &in); err != nil {
		return err
	}
	p, err := h.service.Preview(c.Request.Context(), in.Token)
	if err != nil {
		return err
	}
	return httpx.OK(c, p)
}

// @Summary		Accept an invitation
// @Description	The signed-in user must own the invited address.
// @Tags			Invitations
// @Security		Session
// @Param			body	body		InvitationTokenRequest	true	"Token from the email"
// @Success		200		{object}	httpx.Data[AcceptResponse]
// @Failure		403		{object}	httpx.ErrorBody
// @Failure		404		{object}	httpx.ErrorBody
// @Failure		409		{object}	httpx.ErrorBody
// @Router			/invitations/accept [post]
func (h *Handler) accept(c *gin.Context) error {
	var in InvitationTokenRequest
	if err := httpx.BindJSON(c, &in); err != nil {
		return err
	}
	id, err := h.service.Accept(c.Request.Context(), in.Token)
	if err != nil {
		return err
	}
	return httpx.OK(c, AcceptResponse{OrganizationID: id})
}
