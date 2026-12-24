package handlers

import (
	"errors"
	"net/http"
	"strings"

	"github.com/Surajpragallapati03/activity-tracker/backend/internal/middleware"
	"github.com/Surajpragallapati03/activity-tracker/backend/internal/models"
	"github.com/Surajpragallapati03/activity-tracker/backend/internal/services"
	"github.com/Surajpragallapati03/activity-tracker/backend/internal/utils"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

type UserHandler struct {
	service *services.UserService
	authz   *services.AuthorizationService
}

func NewUserHandler(service *services.UserService, authz *services.AuthorizationService) *UserHandler {
	return &UserHandler{service: service, authz: authz}
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	currentUser := GetCurrentUser(c)

	var req models.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Prevent non-admin users from assigning the admin role
	if currentUser.Role != "admin" && req.Role == "admin" {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "Only administrators can assign the admin role",
		})
		return
	}

	// Non-admin users: if no upline specified, default to themselves
	if currentUser.Role != "admin" && req.UplineID == nil {
		req.UplineID = &currentUser.ID
	}

	user, err := h.service.CreateUserWithPromotion(c.Request.Context(), currentUser, &req)
	if err != nil {
		if isUniqueConstraintError(err) {
			c.JSON(http.StatusConflict, gin.H{"error": "User with this email, phone, or ir_id already exists"})
			return
		}
		if strings.Contains(err.Error(), "forbidden") {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, user)
}

func (h *UserHandler) GetUser(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	user, err := h.service.GetUserByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if user == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	currentUser := GetCurrentUser(c)
	if !h.authz.CanAccessUser(c.Request.Context(), currentUser, user) {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}

	c.JSON(http.StatusOK, user)
}

func (h *UserHandler) UpdateUser(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	targetUser, err := h.service.GetUserByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if targetUser == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	currentUser := GetCurrentUser(c)
	if !h.authz.CanAccessUser(c.Request.Context(), currentUser, targetUser) {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}

	var req models.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if currentUser.Role != "admin" && req.Role == "admin" {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "Only administrators can assign the admin role",
		})
		return
	}

	// Non-admin users cannot change upline_id
	if currentUser.Role != "admin" && req.UplineID != nil {
		// Only reject if upline_id is actually changing
		if targetUser.UplineID == nil || *req.UplineID != *targetUser.UplineID {
			c.JSON(http.StatusForbidden, gin.H{"error": "forbidden: non-admin users cannot change upline"})
			return
		}
	}

	user, err := h.service.UpdateUser(c.Request.Context(), id, &req)
	if err != nil {
		if strings.Contains(err.Error(), "user not found") {
			c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			return
		}
		if isUniqueConstraintError(err) {
			c.JSON(http.StatusConflict, gin.H{"error": "User with this email, phone, or ir_id already exists"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, user)
}

func (h *UserHandler) DeleteUser(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	targetUser, err := h.service.GetUserByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if targetUser == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	currentUser := GetCurrentUser(c)

	// Only admin can delete users
	if currentUser.Role != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Only admin can delete users"})
		return
	}

	// Users cannot delete themselves
	if currentUser.ID == targetUser.ID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Users cannot delete themselves"})
		return
	}

	err = h.service.DeleteUser(c.Request.Context(), id)
	if err != nil {
		if strings.Contains(err.Error(), "user not found") {
			c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *UserHandler) ListUsers(c *gin.Context) {
	var query models.ListUsersQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	query.Search = strings.TrimSpace(query.Search)

	if query.Page == 0 {
		query.Page = 1
	}
	if query.Limit == 0 {
		query.Limit = 20
	}
	if query.Limit > models.MaxListLimit {
		query.Limit = models.MaxListLimit
	}

	currentUser := GetCurrentUser(c)

	// BR-07: hierarchy_root_id selects a person and all their descendants.
	// Applied in SQL before search/pagination (see UserRepository.List), so
	// totals and page counts are correct. Authorizing the root via the same
	// CanAccessUser check as single-user access is sufficient: the subtree of
	// an authorized root (self, or an existing downline) is always itself a
	// subset of what the caller may already see, since the hierarchy is a
	// tree — a downline's descendants are also the caller's downlines.
	if query.HierarchyRootID != "" {
		rootID, err := uuid.Parse(query.HierarchyRootID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid hierarchy_root_id"})
			return
		}

		rootUser, err := h.service.GetUserByID(c.Request.Context(), rootID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if rootUser == nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "hierarchy_root_id not found"})
			return
		}
		if !h.authz.CanAccessUser(c.Request.Context(), currentUser, rootUser) {
			c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}

		resp, err := h.service.ListUsers(c.Request.Context(), &query)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, resp)
		return
	}

	// Non-admin callers with no explicit root: scope to self + all descendants
	// via the same recursive-hierarchy path used above. This reuses repo.List's
	// SQL-side status/search/pagination filtering and unbounded COUNT(*),
	// fixing two bugs the old in-memory fetch-1000-and-filter approach had:
	// it ignored query.Status entirely, and it silently capped the hierarchy
	// at 1000 fetched rows instead of computing it in the database.
	if currentUser.Role != "admin" {
		query.HierarchyRootID = currentUser.ID.String()
	}

	resp, err := h.service.ListUsers(c.Request.Context(), &query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required"`
}

type SetPasswordRequest struct {
	NewPassword string `json:"new_password" binding:"required"`
}

func (h *UserHandler) ChangePassword(c *gin.Context) {
	user := GetCurrentUser(c)
	if user == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing current_password or new_password"})
		return
	}

	if user.PasswordHash == nil || *user.PasswordHash == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user does not have a password"})
		return
	}

	if !utils.VerifyPassword(*user.PasswordHash, req.CurrentPassword) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "current password is incorrect"})
		return
	}

	updateReq := &models.UpdateUserRequest{
		Password: req.NewPassword,
	}

	_, err := h.service.UpdateUser(c.Request.Context(), user.ID, updateReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update password"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "password updated"})
}

func (h *UserHandler) SetPassword(c *gin.Context) {
	user := GetCurrentUser(c)
	if user == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req SetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing new_password"})
		return
	}

	if user.PasswordHash != nil && *user.PasswordHash != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user already has a password"})
		return
	}

	updateReq := &models.UpdateUserRequest{
		Password: req.NewPassword,
	}

	_, err := h.service.UpdateUser(c.Request.Context(), user.ID, updateReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to set password"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "password set"})
}

func GetCurrentUser(c *gin.Context) *models.User {
	return middleware.GetUser(c)
}

func isUniqueConstraintError(err error) bool {
	if err == nil {
		return false
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return true
	}
	return strings.Contains(err.Error(), "duplicate key value violates unique constraint")
}
