package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/Surajpragallapati03/activity-tracker/backend/internal/handlers"
	"github.com/Surajpragallapati03/activity-tracker/backend/internal/repository"
	"github.com/Surajpragallapati03/activity-tracker/backend/internal/services"
)

func SetupFGInviteRoutes(r gin.IRouter, db *pgxpool.Pool, authzService *services.AuthorizationService) {
	fgInviteRepo := repository.NewFGInviteRepository(db)
	planRepo := repository.NewPlanRepository(db)
	inviteRepo := repository.NewInviteRepository(db)
	infoRepo := repository.NewInfoRepository(db)
	fgInviteService := services.NewFGInviteService(fgInviteRepo, planRepo, inviteRepo, infoRepo)
	handler := handlers.NewFGInviteHandler(fgInviteService, authzService)

	plans := r.Group("/plans")
	{
		plans.POST("/:id/fg-invite", handler.CreateFGInvite)
		plans.PUT("/:id/fg-invite", handler.UpdateFGInvite)
		plans.DELETE("/:id/fg-invite", handler.DeleteFGInvite)
	}

	r.GET("/fg-invites", handler.ListFGInvites)
}
