package subscriptions

import (
	"github.com/gin-gonic/gin"

	"instantevent/internal/modules/rbac"
	"instantevent/internal/platform/httpx"
)

type Handler struct{ service *Service }

func NewHandler(s *Service) *Handler { return &Handler{service: s} }

// Register takes a group with a verified membership, and one restricted to Super Admins.
func (h *Handler) Register(org, admin gin.IRoutes, g *rbac.Guard) {
	org.GET("/subscription", g.Require(rbac.SubscriptionView), httpx.Handle(h.overview))
	org.POST("/subscription/request", g.Require(rbac.SubscriptionManage), httpx.Handle(h.ask))
	org.DELETE("/subscription/request", g.Require(rbac.SubscriptionManage), httpx.Handle(h.withdraw))

	admin.GET("/plans", httpx.Handle(h.plans))
	admin.POST("/plans", httpx.Handle(h.createPlan))
	admin.PUT("/plans/:id", httpx.Handle(h.updatePlan))
	admin.GET("/subscription-requests", httpx.Handle(h.requests))
	admin.POST("/subscription-requests/:id/decline", httpx.Handle(h.decline))
	admin.PUT("/organizations/:id/subscription", httpx.Handle(h.activate))
}

// @Summary  Get the plan, its limits and what is used
// @Tags     Subscriptions
// @Security Session
// @Param    orgId path string true "Organization ID"
// @Success  200 {object} httpx.Data[Overview]
// @Failure  403 {object} httpx.ErrorBody
// @Router   /organizations/{orgId}/subscription [get]
func (h *Handler) overview(c *gin.Context) error {
	out, err := h.service.Overview(c.Request.Context(), rbac.AccessFrom(c).OrganizationID)
	if err != nil {
		return err
	}
	return httpx.OK(c, out)
}

// @Summary  Ask for another plan
// @Description A Super Admin activates it by hand. Nothing is charged by the platform.
// @Tags     Subscriptions
// @Security Session
// @Param    orgId path string true "Organization ID"
// @Param    body body RequestInput true "Plan"
// @Success  201 {object} httpx.Data[Overview]
// @Failure  400 {object} httpx.ErrorBody
// @Failure  409 {object} httpx.ErrorBody
// @Router   /organizations/{orgId}/subscription/request [post]
func (h *Handler) ask(c *gin.Context) error {
	var in RequestInput
	if err := httpx.BindJSON(c, &in); err != nil {
		return err
	}
	out, err := h.service.Ask(c.Request.Context(), rbac.AccessFrom(c).OrganizationID, in)
	if err != nil {
		return err
	}
	return httpx.Created(c, out)
}

// @Summary  Withdraw the pending request
// @Tags     Subscriptions
// @Security Session
// @Param    orgId path string true "Organization ID"
// @Success  204
// @Failure  404 {object} httpx.ErrorBody
// @Router   /organizations/{orgId}/subscription/request [delete]
func (h *Handler) withdraw(c *gin.Context) error {
	if err := h.service.Withdraw(c.Request.Context(), rbac.AccessFrom(c).OrganizationID); err != nil {
		return err
	}
	return httpx.NoContent(c)
}

// @Summary  List every plan
// @Tags     Admin
// @Security Session
// @Success  200 {object} httpx.Data[[]Plan]
// @Router   /admin/plans [get]
func (h *Handler) plans(c *gin.Context) error {
	list, err := h.service.Plans(c.Request.Context(), true)
	if err != nil {
		return err
	}
	return httpx.OK(c, list)
}

// @Summary  Create a plan
// @Tags     Admin
// @Security Session
// @Param    body body PlanInput true "Plan"
// @Success  201 {object} httpx.Data[Plan]
// @Failure  422 {object} httpx.ErrorBody
// @Router   /admin/plans [post]
func (h *Handler) createPlan(c *gin.Context) error {
	var in PlanInput
	if err := httpx.BindJSON(c, &in); err != nil {
		return err
	}
	p, err := h.service.SavePlan(c.Request.Context(), nil, in)
	if err != nil {
		return err
	}
	return httpx.Created(c, p)
}

// @Summary  Replace a plan
// @Description New limits apply at once to the organizations that have the plan. They only stop new usage.
// @Tags     Admin
// @Security Session
// @Param    id path string true "Plan ID"
// @Param    body body PlanInput true "Plan"
// @Success  200 {object} httpx.Data[Plan]
// @Failure  404 {object} httpx.ErrorBody
// @Failure  409 {object} httpx.ErrorBody
// @Failure  422 {object} httpx.ErrorBody
// @Router   /admin/plans/{id} [put]
func (h *Handler) updatePlan(c *gin.Context) error {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		return err
	}
	var in PlanInput
	if err := httpx.BindJSON(c, &in); err != nil {
		return err
	}
	p, err := h.service.SavePlan(c.Request.Context(), &id, in)
	if err != nil {
		return err
	}
	return httpx.OK(c, p)
}

// @Summary  List the plan requests that wait for an answer
// @Tags     Admin
// @Security Session
// @Success  200 {object} httpx.Data[[]PendingLine]
// @Router   /admin/subscription-requests [get]
func (h *Handler) requests(c *gin.Context) error {
	list, err := h.service.PendingRequests(c.Request.Context())
	if err != nil {
		return err
	}
	return httpx.OK(c, list)
}

// @Summary  Decline a plan request
// @Tags     Admin
// @Security Session
// @Param    id path string true "Request ID"
// @Success  204
// @Failure  404 {object} httpx.ErrorBody
// @Router   /admin/subscription-requests/{id}/decline [post]
func (h *Handler) decline(c *gin.Context) error {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		return err
	}
	if err := h.service.Decline(c.Request.Context(), id); err != nil {
		return err
	}
	return httpx.NoContent(c)
}

// @Summary  Give a plan to an organization
// @Description Accepts the pending request for this plan, if there is one.
// @Tags     Admin
// @Security Session
// @Param    id path string true "Organization ID"
// @Param    body body ActivationInput true "Plan and end"
// @Success  200 {object} httpx.Data[Overview]
// @Failure  400 {object} httpx.ErrorBody
// @Failure  404 {object} httpx.ErrorBody
// @Failure  422 {object} httpx.ErrorBody
// @Router   /admin/organizations/{id}/subscription [put]
func (h *Handler) activate(c *gin.Context) error {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		return err
	}
	var in ActivationInput
	if err := httpx.BindJSON(c, &in); err != nil {
		return err
	}
	if err := h.service.Activate(c.Request.Context(), id, in); err != nil {
		return err
	}
	out, err := h.service.Overview(c.Request.Context(), id)
	if err != nil {
		return err
	}
	return httpx.OK(c, out)
}
