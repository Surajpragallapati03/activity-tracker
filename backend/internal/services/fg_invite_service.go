package services

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/Surajpragallapati03/activity-tracker/backend/internal/models"
	"github.com/Surajpragallapati03/activity-tracker/backend/internal/repository"
)

type FGInviteService struct {
	repo      *repository.FGInviteRepository
	planRepo  *repository.PlanRepository
	inviteRepo *repository.InviteRepository
	infoRepo  *repository.InfoRepository
}

func NewFGInviteService(repo *repository.FGInviteRepository, planRepo *repository.PlanRepository, inviteRepo *repository.InviteRepository, infoRepo *repository.InfoRepository) *FGInviteService {
	return &FGInviteService{repo: repo, planRepo: planRepo, inviteRepo: inviteRepo, infoRepo: infoRepo}
}

// GetPlanForAuth lets the handler fetch-then-authorize without reaching into
// the repository layer directly.
func (s *FGInviteService) GetPlanForAuth(ctx context.Context, planID uuid.UUID) (*models.Plan, error) {
	return s.planRepo.GetByID(ctx, planID)
}

func (s *FGInviteService) GetByPlanID(ctx context.Context, planID uuid.UUID) (*models.FGInviteBrief, error) {
	fg, err := s.repo.GetByPlanID(ctx, planID)
	if err != nil {
		return nil, err
	}
	if fg == nil {
		return nil, nil
	}
	return fg.ToBrief(), nil
}

func validateFGInviteRequest(req *models.FGInviteRequest) (time.Time, *time.Time, error) {
	if !isValidMode(req.Mode) {
		return time.Time{}, nil, fmt.Errorf("invalid mode: %s", req.Mode)
	}

	if err := validateDateFormat(req.MeetingDate); err != nil {
		return time.Time{}, nil, err
	}
	meetingDate, _ := time.Parse("2006-01-02", req.MeetingDate)

	normalizedMeetingTime := normalizeOptionalString(req.MeetingTime)
	var meetingTimePtr *time.Time
	if normalizedMeetingTime != nil {
		if err := validateTimeFormat(*normalizedMeetingTime); err != nil {
			return time.Time{}, nil, err
		}
		t, _ := time.Parse("15:04:05", *normalizedMeetingTime)
		meetingTimePtr = &t
	}

	return meetingDate, meetingTimePtr, nil
}

// validateOwnershipConsistency ensures Plan.ir_id == Invite.ir_id == Info.ir_id
func (s *FGInviteService) validateOwnershipConsistency(ctx context.Context, plan *models.Plan) error {
	invite, err := s.inviteRepo.GetByID(ctx, plan.InviteID)
	if err != nil {
		return err
	}
	if invite == nil {
		return fmt.Errorf("invalid plan: linked invite not found")
	}

	info, err := s.infoRepo.GetByID(ctx, invite.InfoID)
	if err != nil {
		return err
	}
	if info == nil {
		return fmt.Errorf("invalid plan: linked info not found")
	}

	if plan.IRID != invite.IRID || invite.IRID != info.IRID {
		return fmt.Errorf("invalid: ownership mismatch between plan, invite, and info")
	}

	return nil
}

func (s *FGInviteService) CreateFGInvite(ctx context.Context, planID uuid.UUID, req *models.FGInviteRequest) (*models.FGInviteBrief, error) {
	plan, err := s.planRepo.GetByID(ctx, planID)
	if err != nil {
		return nil, err
	}
	if plan == nil {
		return nil, fmt.Errorf("plan not found")
	}

	if err := s.validateOwnershipConsistency(ctx, plan); err != nil {
		return nil, err
	}

	meetingDate, meetingTimePtr, err := validateFGInviteRequest(req)
	if err != nil {
		return nil, err
	}

	fg := &models.FGInvite{
		ID:          uuid.New(),
		PlanID:      planID,
		MeetingDate: meetingDate,
		MeetingTime: meetingTimePtr,
		Mode:        req.Mode,
	}

	if err := s.repo.Create(ctx, fg); err != nil {
		return nil, err
	}

	return fg.ToBrief(), nil
}

func (s *FGInviteService) UpdateFGInvite(ctx context.Context, planID uuid.UUID, req *models.FGInviteRequest) (*models.FGInviteBrief, error) {
	meetingDate, meetingTimePtr, err := validateFGInviteRequest(req)
	if err != nil {
		return nil, err
	}

	fg, err := s.repo.UpdateByPlanID(ctx, planID, meetingDate, meetingTimePtr, req.Mode)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("fg invite not found")
		}
		return nil, err
	}

	return fg.ToBrief(), nil
}

func (s *FGInviteService) DeleteFGInvite(ctx context.Context, planID uuid.UUID) error {
	err := s.repo.DeleteByPlanID(ctx, planID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return fmt.Errorf("fg invite not found")
		}
		return err
	}
	return nil
}

func (s *FGInviteService) ListFGInvites(ctx context.Context, query *models.ListFGInvitesQuery) (*models.ListFGInvitesResponse, error) {
	if query.StartDate != "" {
		if err := validateDateFormat(query.StartDate); err != nil {
			return nil, fmt.Errorf("invalid start_date format: %w", err)
		}
	}

	if query.EndDate != "" {
		if err := validateDateFormat(query.EndDate); err != nil {
			return nil, fmt.Errorf("invalid end_date format: %w", err)
		}
	}

	items, total, err := s.repo.List(ctx, query)
	if err != nil {
		return nil, err
	}

	if items == nil {
		items = []models.FGInviteListItem{}
	}

	return &models.ListFGInvitesResponse{
		Data:  items,
		Total: total,
		Page:  query.Page,
		Limit: query.Limit,
	}, nil
}
