package handlers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/Surajpragallapati03/activity-tracker/backend/internal/middleware"
	"github.com/Surajpragallapati03/activity-tracker/backend/internal/models"
	"github.com/Surajpragallapati03/activity-tracker/backend/internal/services"
)

type FGInviteHandler struct {
	service *services.FGInviteService
	authz   *services.AuthorizationService
}

func NewFGInviteHandler(service *services.FGInviteService, authz *services.AuthorizationService) *FGInviteHandler {
	return &FGInviteHandler{service: service, authz: authz}
}

// authorizePlan fetches the plan by :id and checks the caller can act on its
// owner. Returns nil (after writing the response) if the request should stop.
func (h *FGInviteHandler) authorizePlan(c *gin.Context) *models.Plan {
	planID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid plan ID"})
		return nil
	}

	plan, err := h.service.GetPlanForAuth(c.Request.Context(), planID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return nil
	}
	if plan == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Plan not found"})
		return nil
	}

	user := middleware.GetUser(c)
	if !h.authz.CanAccessActivityForIR(c.Request.Context(), user, plan.IRID) {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return nil
	}

	return plan
}

func (h *FGInviteHandler) CreateFGInvite(c *gin.Context) {
	plan := h.authorizePlan(c)
	if plan == nil {
		return
	}

	existing, err := h.service.GetByPlanID(c.Request.Context(), plan.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if existing != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "fg invite already exists for this plan"})
		return
	}

	var req models.FGInviteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	fg, err := h.service.CreateFGInvite(c.Request.Context(), plan.ID, &req)
	if err != nil {
		if strings.Contains(err.Error(), "invalid") {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if isUniqueConstraintError(err) {
			c.JSON(http.StatusConflict, gin.H{"error": "fg invite already exists for this plan"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, fg)
}

func (h *FGInviteHandler) UpdateFGInvite(c *gin.Context) {
	plan := h.authorizePlan(c)
	if plan == nil {
		return
	}

	existing, err := h.service.GetByPlanID(c.Request.Context(), plan.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if existing == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "FG invite not found"})
		return
	}

	var req models.FGInviteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	fg, err := h.service.UpdateFGInvite(c.Request.Context(), plan.ID, &req)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, gin.H{"error": "FG invite not found"})
			return
		}
		if strings.Contains(err.Error(), "invalid") {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, fg)
}

func (h *FGInviteHandler) DeleteFGInvite(c *gin.Context) {
	plan := h.authorizePlan(c)
	if plan == nil {
		return
	}

	existing, err := h.service.GetByPlanID(c.Request.Context(), plan.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if existing == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "FG invite not found"})
		return
	}

	if err := h.service.DeleteFGInvite(c.Request.Context(), plan.ID); err != nil {
		if strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, gin.H{"error": "FG invite not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *FGInviteHandler) ListFGInvites(c *gin.Context) {
	var query models.ListFGInvitesQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if query.Page == 0 {
		query.Page = 1
	}
	if query.Limit == 0 {
		query.Limit = 10
	}
	if query.Limit > models.MaxListLimit {
		query.Limit = models.MaxListLimit
	}

	user := middleware.GetUser(c)

	if query.IRID != "" {
		if !h.authz.CanAccessActivityForIR(c.Request.Context(), user, query.IRID) {
			c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}
	} else {
		accessibleIRs, err := h.authz.GetAccessibleIRIDs(c.Request.Context(), user)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "authorization check failed"})
			return
		}
		query.AccessibleIRIDs = accessibleIRs
	}

	resp, err := h.service.ListFGInvites(c.Request.Context(), &query)
	if err != nil {
		if strings.Contains(err.Error(), "invalid") {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}
