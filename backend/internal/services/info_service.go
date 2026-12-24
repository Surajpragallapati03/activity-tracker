package services

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/Surajpragallapati03/activity-tracker/backend/internal/models"
	"github.com/Surajpragallapati03/activity-tracker/backend/internal/repository"
)

type InfoService struct {
	repo       *repository.InfoRepository
	userRepo   *repository.UserRepository
}

func NewInfoService(repo *repository.InfoRepository, userRepo *repository.UserRepository) *InfoService {
	return &InfoService{repo: repo, userRepo: userRepo}
}

func (s *InfoService) CreateInfo(ctx context.Context, req *models.CreateInfoRequest) (*models.Info, error) {
	if req.Response == nil || *req.Response == "" {
		return nil, fmt.Errorf("response is required")
	}
	if !isValidResponse(*req.Response) {
		return nil, fmt.Errorf("invalid response: %s", *req.Response)
	}

	status, err := resolveInfoStatus(*req.Response, req.Status)
	if err != nil {
		return nil, err
	}

	createdByID, err := uuid.Parse(req.CreatedBy)
	if err != nil {
		return nil, fmt.Errorf("invalid created_by: %s", req.CreatedBy)
	}

	user, err := s.userRepo.GetByID(ctx, createdByID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, fmt.Errorf("user not found")
	}

	info := &models.Info{
		IRID:         req.IRID,
		ProspectName: req.ProspectName,
		Phone:        req.Phone,
		Response:     req.Response,
		Status:       &status,
		Remarks:      req.Remarks,
		CreatedBy:    createdByID,
	}

	err = s.repo.Create(ctx, info)
	if err != nil {
		return nil, err
	}

	return info, nil
}

// resolveInfoStatus returns the Info status to persist for a Response.
// An explicit valid status is a manual override and is used as-is; an
// explicit but unrecognized status is a validation error, never silently
// replaced. Otherwise the mapped default for the response is derived.
func resolveInfoStatus(response string, explicitStatus *string) (string, error) {
	if explicitStatus != nil && *explicitStatus != "" {
		if !models.IsValidInfoStatus(*explicitStatus) {
			return "", fmt.Errorf("invalid status: %s", *explicitStatus)
		}
		return *explicitStatus, nil
	}
	return models.DefaultInfoStatusForResponse(response), nil
}

func (s *InfoService) GetInfoByID(ctx context.Context, id uuid.UUID) (*models.Info, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *InfoService) UpdateInfo(ctx context.Context, id uuid.UUID, req *models.UpdateInfoRequest) (*models.Info, error) {
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, fmt.Errorf("info not found")
	}

	newResponse := existing.Response
	if req.Response != nil && *req.Response != "" {
		if !isValidResponse(*req.Response) {
			return nil, fmt.Errorf("invalid response: %s", *req.Response)
		}
		newResponse = req.Response
	}
	if newResponse == nil {
		return nil, fmt.Errorf("response is required")
	}
	responseChanged := existing.Response == nil || *existing.Response != *newResponse

	var status string
	if req.Status != nil && *req.Status != "" {
		if !models.IsValidInfoStatus(*req.Status) {
			return nil, fmt.Errorf("invalid status: %s", *req.Status)
		}
		status = *req.Status
	} else if responseChanged {
		status = models.DefaultInfoStatusForResponse(*newResponse)
	} else if existing.Status != nil && models.IsValidInfoStatus(*existing.Status) {
		status = *existing.Status
	} else {
		status = models.DefaultInfoStatusForResponse(*newResponse)
	}

	req.Response = newResponse
	req.Status = &status

	err = s.repo.Update(ctx, id, req)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("info not found")
		}
		return nil, err
	}

	return s.repo.GetByID(ctx, id)
}

func (s *InfoService) DeleteInfo(ctx context.Context, id uuid.UUID) error {
	err := s.repo.Delete(ctx, id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return fmt.Errorf("info not found")
		}
		return err
	}
	return nil
}

func (s *InfoService) ListInfos(ctx context.Context, query *models.ListInfosQuery) (*models.ListInfosResponse, error) {
	infos, total, err := s.repo.List(ctx, query)
	if err != nil {
		return nil, err
	}

	if infos == nil {
		infos = []models.Info{}
	}

	return &models.ListInfosResponse{
		Data:  infos,
		Total: total,
		Page:  query.Page,
		Limit: query.Limit,
	}, nil
}

func isValidResponse(response string) bool {
	validResponses := map[string]bool{
		"A":  true,
		"AB": true,
		"B":  true,
		"BC": true,
		"C":  true,
	}
	return validResponses[response]
}
