package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/Surajpragallapati03/activity-tracker/backend/internal/models"
	"github.com/Surajpragallapati03/activity-tracker/backend/internal/repository"
	"github.com/Surajpragallapati03/activity-tracker/backend/internal/utils"
)

type DailyUpdateService struct {
	db              *pgxpool.Pool
	dailyUpdateRepo *repository.DailyUpdateRepository
}

func NewDailyUpdateService(
	db *pgxpool.Pool,
	dailyUpdateRepo *repository.DailyUpdateRepository,
) *DailyUpdateService {
	return &DailyUpdateService{
		db:              db,
		dailyUpdateRepo: dailyUpdateRepo,
	}
}

func (s *DailyUpdateService) GetDailyUpdate(ctx context.Context, irID string, date string) (*models.DailyUpdateResponse, error) {
	// Validate date format
	_, err := time.Parse("2006-01-02", date)
	if err != nil {
		return nil, fmt.Errorf("invalid date format, use YYYY-MM-DD")
	}

	infos, err := s.dailyUpdateRepo.GetInfosForDate(ctx, irID, date)
	if err != nil {
		return nil, err
	}

	invites, err := s.dailyUpdateRepo.GetInvitesForDate(ctx, irID, date)
	if err != nil {
		return nil, err
	}

	plans, err := s.dailyUpdateRepo.GetPlansForDate(ctx, irID, date)
	if err != nil {
		return nil, err
	}

	// Handle nil slices
	if infos == nil {
		infos = []models.Info{}
	}
	if invites == nil {
		invites = []models.InviteResponse{}
	}
	if plans == nil {
		plans = []models.Plan{}
	}
	return &models.DailyUpdateResponse{
		Date:    date,
		Infos:   infos,
		Invites: invites,
		Plans:   plans,
	}, nil
}

func (s *DailyUpdateService) SaveDailyUpdate(ctx context.Context, req *models.DailyUpdateRequest, currentUser *models.User) (*models.DailyUpdateResponse, error) {
	// Validate and parse date
	activityDate, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		return nil, fmt.Errorf("invalid date format, use YYYY-MM-DD")
	}

	targetIRID := utils.NormalizeIRID(req.TargetIRID)
	if targetIRID == "" {
		targetIRID = currentUser.IRID
	}

	// Start transaction
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	// Process all activities
	if req.Infos != nil {
		for _, activity := range req.Infos {
			err := s.processInfo(ctx, tx, activity, currentUser, activityDate, targetIRID)
			if err != nil {
				return nil, err
			}
		}
	}

	if req.Invites != nil {
		for _, activity := range req.Invites {
			err := s.processInvite(ctx, tx, activity, req.Date, currentUser, targetIRID)
			if err != nil {
				return nil, err
			}
		}
	}

	if req.Plans != nil {
		for _, activity := range req.Plans {
			err := s.processPlan(ctx, tx, activity, currentUser, activityDate, targetIRID)
			if err != nil {
				return nil, err
			}
		}
	}

	// Commit transaction
	err = tx.Commit(ctx)
	if err != nil {
		return nil, err
	}

	// Fetch and return updated data
	return s.GetDailyUpdate(ctx, targetIRID, req.Date)
}

func (s *DailyUpdateService) processInfo(ctx context.Context, tx pgx.Tx, activity models.DailyUpdateActivityRequest, currentUser *models.User, activityDate time.Time, targetIRID string) error {
	switch activity.Action {
	case "create":
		return s.createInfoInTx(ctx, tx, activity, currentUser, activityDate, targetIRID)
	case "update":
		return s.updateInfoInTx(ctx, tx, activity)
	case "delete":
		return s.deleteInfoInTx(ctx, tx, activity)
	default:
		return fmt.Errorf("invalid action for info: %s", activity.Action)
	}
}

func (s *DailyUpdateService) createInfoInTx(ctx context.Context, tx pgx.Tx, activity models.DailyUpdateActivityRequest, currentUser *models.User, activityDate time.Time, targetIRID string) error {
	data := activity.Data

	prospectName, ok := data["prospect_name"].(string)
	if !ok {
		return errors.New("missing or invalid prospect_name")
	}

	response := extractOptionalString(data, "response")
	if response == nil || *response == "" {
		return errors.New("response is required")
	}
	if !isValidResponse(*response) {
		return fmt.Errorf("invalid response: %s", *response)
	}

	status, err := resolveInfoStatus(*response, extractOptionalString(data, "status"))
	if err != nil {
		return err
	}

	phone := extractOptionalString(data, "phone")
	remarks := extractOptionalString(data, "remarks")

	id := uuid.New()
	query := `INSERT INTO infos (id, ir_id, prospect_name, phone, response, status, remarks, created_by, created_at, updated_at)
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $9)`

	_, err = tx.Exec(ctx, query, id, targetIRID, prospectName, phone, *response, status, remarks, currentUser.ID, activityDate)
	return err
}

func (s *DailyUpdateService) updateInfoInTx(ctx context.Context, tx pgx.Tx, activity models.DailyUpdateActivityRequest) error {
	if activity.ID == "" {
		return errors.New("id required for update")
	}

	infoID, err := uuid.Parse(activity.ID)
	if err != nil {
		return fmt.Errorf("invalid info id")
	}

	var existingResponse, existingStatus *string
	err = tx.QueryRow(ctx, "SELECT response, status FROM infos WHERE id = $1", infoID).Scan(&existingResponse, &existingStatus)
	if err != nil {
		return fmt.Errorf("info not found")
	}

	updateClauses := []string{}
	args := []interface{}{}
	argNum := 1

	data := activity.Data

	if IRID, ok := data["ir_id"].(string); ok && IRID != "" {
		updateClauses = append(updateClauses, fmt.Sprintf("ir_id = $%d", argNum))
		args = append(args, utils.NormalizeIRID(IRID))
		argNum++
	}

	if prospectName, ok := data["prospect_name"].(string); ok && prospectName != "" {
		updateClauses = append(updateClauses, fmt.Sprintf("prospect_name = $%d", argNum))
		args = append(args, prospectName)
		argNum++
	}

	newResponse := existingResponse
	if respVal, ok := data["response"].(string); ok && respVal != "" {
		if !isValidResponse(respVal) {
			return fmt.Errorf("invalid response: %s", respVal)
		}
		newResponse = &respVal
	}
	if newResponse == nil {
		return errors.New("response is required")
	}
	responseChanged := existingResponse == nil || *existingResponse != *newResponse

	var status string
	if statusVal, ok := data["status"].(string); ok && statusVal != "" {
		if !models.IsValidInfoStatus(statusVal) {
			return fmt.Errorf("invalid status: %s", statusVal)
		}
		status = statusVal
	} else if responseChanged {
		status = models.DefaultInfoStatusForResponse(*newResponse)
	} else if existingStatus != nil && models.IsValidInfoStatus(*existingStatus) {
		status = *existingStatus
	} else {
		status = models.DefaultInfoStatusForResponse(*newResponse)
	}

	updateClauses = append(updateClauses, fmt.Sprintf("response = $%d", argNum))
	args = append(args, *newResponse)
	argNum++

	updateClauses = append(updateClauses, fmt.Sprintf("status = $%d", argNum))
	args = append(args, status)
	argNum++

	if phone, ok := data["phone"]; ok {
		updateClauses = append(updateClauses, fmt.Sprintf("phone = $%d", argNum))
		args = append(args, phone)
		argNum++
	}

	if remarks, ok := data["remarks"]; ok {
		updateClauses = append(updateClauses, fmt.Sprintf("remarks = $%d", argNum))
		args = append(args, remarks)
		argNum++
	}

	if len(updateClauses) == 0 {
		return nil
	}

	updateClauses = append(updateClauses, fmt.Sprintf("updated_at = now()"))
	args = append(args, infoID)

	query := fmt.Sprintf("UPDATE infos SET %s WHERE id = $%d", buildUpdateClause(updateClauses), argNum)
	_, err = tx.Exec(ctx, query, args...)
	return err
}

func (s *DailyUpdateService) deleteInfoInTx(ctx context.Context, tx pgx.Tx, activity models.DailyUpdateActivityRequest) error {
	if activity.ID == "" {
		return errors.New("id required for delete")
	}

	infoID, err := uuid.Parse(activity.ID)
	if err != nil {
		return fmt.Errorf("invalid info id")
	}

	_, err = tx.Exec(ctx, "DELETE FROM infos WHERE id = $1", infoID)
	return err
}

func (s *DailyUpdateService) processInvite(ctx context.Context, tx pgx.Tx, activity models.DailyUpdateActivityRequest, dailyUpdateDate string, currentUser *models.User, targetIRID string) error {
	switch activity.Action {
	case "create":
		return s.createInviteInTx(ctx, tx, activity, dailyUpdateDate, currentUser, targetIRID)
	case "update":
		return s.updateInviteInTx(ctx, tx, activity)
	case "delete":
		return s.deleteInviteInTx(ctx, tx, activity)
	default:
		return fmt.Errorf("invalid action for invite: %s", activity.Action)
	}
}

func (s *DailyUpdateService) createInviteInTx(ctx context.Context, tx pgx.Tx, activity models.DailyUpdateActivityRequest, dailyUpdateDate string, currentUser *models.User, targetIRID string) error {
	data := activity.Data

	isDKD := false
	if dkd, ok := data["isDKD"].(bool); ok {
		isDKD = dkd
	}

	var infoUUID uuid.UUID
	var irID string

	if isDKD {
		// DKD mode: create Info first with response="A"
		prospectName, ok := data["prospect_name"].(string)
		if !ok {
			return errors.New("missing or invalid prospect_name for DKD")
		}

		phone := extractOptionalString(data, "phone")

		infoUUID = uuid.New()
		irID = targetIRID

		infoQuery := `INSERT INTO infos (id, ir_id, prospect_name, phone, response, status, remarks, created_by, created_at, updated_at)
		              VALUES ($1, $2, $3, $4, $5, $6, $7, $8, now(), now())`

		_, err := tx.Exec(ctx, infoQuery, infoUUID, irID, prospectName, phone, "A", models.DefaultInfoStatusForResponse("A"), nil, currentUser.ID)
		if err != nil {
			return fmt.Errorf("failed to create info in DKD: %w", err)
		}
	} else {
		// Normal mode: use existing info_id
		infoID, ok := data["info_id"].(string)
		if !ok {
			return errors.New("missing or invalid info_id")
		}

		var err error
		infoUUID, err = uuid.Parse(infoID)
		if err != nil {
			return fmt.Errorf("invalid info_id")
		}

		// Get ir_id from the info record
		err = tx.QueryRow(ctx, "SELECT ir_id FROM infos WHERE id = $1", infoUUID).Scan(&irID)
		if err != nil {
			return fmt.Errorf("cannot get ir_id from info: %w", err)
		}
		irID = utils.NormalizeIRID(irID)

		// Validate that the info belongs to targetIRID
		if irID != targetIRID {
			return fmt.Errorf("info does not belong to target IR")
		}
	}

	var meetingDate *time.Time
	var meetingTime *time.Time

	// Default meeting_date to daily update date if not provided
	if mdStr, ok := data["meeting_date"].(string); ok && mdStr != "" {
		md, err := time.Parse("2006-01-02", mdStr)
		if err == nil {
			meetingDate = &md
		}
	} else {
		// Default to daily update date
		md, err := time.Parse("2006-01-02", dailyUpdateDate)
		if err == nil {
			meetingDate = &md
		}
	}

	if mtStr, ok := data["meeting_time"].(string); ok && mtStr != "" {
		mt, err := time.Parse("15:04:05", mtStr)
		if err == nil {
			meetingTime = &mt
		}
	}

	mode := extractOptionalString(data, "mode")

	id := uuid.New()
	query := `INSERT INTO invites (id, info_id, ir_id, meeting_date, meeting_time, mode, created_at, updated_at)
	          VALUES ($1, $2, $3, $4, $5, $6, now(), now())`

	_, err := tx.Exec(ctx, query, id, infoUUID, irID, meetingDate, meetingTime, mode)
	return err
}

func (s *DailyUpdateService) updateInviteInTx(ctx context.Context, tx pgx.Tx, activity models.DailyUpdateActivityRequest) error {
	if activity.ID == "" {
		return errors.New("id required for update")
	}

	inviteID, err := uuid.Parse(activity.ID)
	if err != nil {
		return fmt.Errorf("invalid invite id")
	}

	updateClauses := []string{}
	args := []interface{}{}
	argNum := 1

	data := activity.Data

	if mdStr, ok := data["meeting_date"].(string); ok {
		if mdStr == "" {
			updateClauses = append(updateClauses, fmt.Sprintf("meeting_date = NULL"))
		} else {
			md, err := time.Parse("2006-01-02", mdStr)
			if err == nil {
				updateClauses = append(updateClauses, fmt.Sprintf("meeting_date = $%d", argNum))
				args = append(args, md)
				argNum++
			}
		}
	}

	if mtStr, ok := data["meeting_time"].(string); ok {
		if mtStr == "" {
			updateClauses = append(updateClauses, fmt.Sprintf("meeting_time = NULL"))
		} else {
			mt, err := time.Parse("15:04:05", mtStr)
			if err == nil {
				updateClauses = append(updateClauses, fmt.Sprintf("meeting_time = $%d", argNum))
				args = append(args, mt)
				argNum++
			}
		}
	}

	if mode, ok := data["mode"]; ok {
		updateClauses = append(updateClauses, fmt.Sprintf("mode = $%d", argNum))
		args = append(args, mode)
		argNum++
	}

	if len(updateClauses) == 0 {
		return nil
	}

	updateClauses = append(updateClauses, fmt.Sprintf("updated_at = now()"))
	args = append(args, inviteID)

	query := fmt.Sprintf("UPDATE invites SET %s WHERE id = $%d", buildUpdateClause(updateClauses), argNum)
	_, err = tx.Exec(ctx, query, args...)
	return err
}

func (s *DailyUpdateService) deleteInviteInTx(ctx context.Context, tx pgx.Tx, activity models.DailyUpdateActivityRequest) error {
	if activity.ID == "" {
		return errors.New("id required for delete")
	}

	inviteID, err := uuid.Parse(activity.ID)
	if err != nil {
		return fmt.Errorf("invalid invite id")
	}

	_, err = tx.Exec(ctx, "DELETE FROM invites WHERE id = $1", inviteID)
	return err
}

func (s *DailyUpdateService) processPlan(ctx context.Context, tx pgx.Tx, activity models.DailyUpdateActivityRequest, currentUser *models.User, activityDate time.Time, targetIRID string) error {
	switch activity.Action {
	case "create":
		return s.createPlanInTx(ctx, tx, activity, currentUser, activityDate, targetIRID)
	case "update":
		return s.updatePlanInTx(ctx, tx, activity)
	case "delete":
		return s.deletePlanInTx(ctx, tx, activity)
	default:
		return fmt.Errorf("invalid action for plan: %s", activity.Action)
	}
}

func (s *DailyUpdateService) createPlanInTx(ctx context.Context, tx pgx.Tx, activity models.DailyUpdateActivityRequest, currentUser *models.User, activityDate time.Time, targetIRID string) error {
	data := activity.Data

	isDKD := false
	if dkd, ok := data["isDKD"].(bool); ok {
		isDKD = dkd
	}

	ul1, ok := data["ul1"].(string)
	if !ok {
		return errors.New("missing or invalid ul1")
	}

	ul2, ok := data["ul2"].(string)
	if !ok {
		return errors.New("missing or invalid ul2")
	}

	quotedAmount, ok := data["quoted_amount"].(string)
	if !ok {
		return errors.New("missing or invalid quoted_amount")
	}

	var expectedUVs float64
	if euv, ok := data["expected_uvs"].(float64); ok {
		expectedUVs = euv
	} else if euvStr, ok := data["expected_uvs"].(string); ok {
		_, err := fmt.Sscanf(euvStr, "%f", &expectedUVs)
		if err != nil {
			return errors.New("invalid expected_uvs")
		}
	} else {
		return errors.New("missing or invalid expected_uvs")
	}

	remarks, ok := data["remarks"].(string)
	if !ok {
		remarks = ""
	}

	var inviteUUID uuid.UUID
	var irID string

	if isDKD {
		// DKD mode: create Info and Invite first
		prospectName, ok := data["prospect_name"].(string)
		if !ok {
			return errors.New("missing or invalid prospect_name for DKD plan")
		}

		phone := extractOptionalString(data, "phone")

		// Create Info with response="A"
		infoID := uuid.New()
		irID = targetIRID
		infoQuery := `INSERT INTO infos (id, ir_id, prospect_name, phone, response, status, remarks, created_by, created_at, updated_at)
		              VALUES ($1, $2, $3, $4, $5, $6, $7, $8, now(), now())`

		_, err := tx.Exec(ctx, infoQuery, infoID, irID, prospectName, phone, "A", models.DefaultInfoStatusForResponse("A"), nil, currentUser.ID)
		if err != nil {
			return fmt.Errorf("failed to create info in DKD plan: %w", err)
		}

		// Create Invite using the new Info ID
		inviteUUID = uuid.New()
		mode := "virtual"
		if m, ok := data["mode"].(string); ok && m != "" {
			mode = m
		}
		inviteQuery := `INSERT INTO invites (id, info_id, ir_id, mode, created_at, updated_at)
		               VALUES ($1, $2, $3, $4, now(), now())`

		_, err = tx.Exec(ctx, inviteQuery, inviteUUID, infoID, irID, mode)
		if err != nil {
			return fmt.Errorf("failed to create invite in DKD plan: %w", err)
		}
	} else {
		// Normal mode: use existing invite_id
		inviteID, ok := data["invite_id"].(string)
		if !ok {
			return errors.New("missing or invalid invite_id")
		}

		var err error
		inviteUUID, err = uuid.Parse(inviteID)
		if err != nil {
			return fmt.Errorf("invalid invite_id")
		}

		// Get ir_id from the invite record
		err = tx.QueryRow(ctx, "SELECT ir_id FROM invites WHERE id = $1", inviteUUID).Scan(&irID)
		if err != nil {
			return fmt.Errorf("cannot get ir_id from invite: %w", err)
		}
		irID = utils.NormalizeIRID(irID)

		// Validate that the invite belongs to targetIRID
		if irID != targetIRID {
			return fmt.Errorf("invite does not belong to target IR")
		}
	}

	// Read optional pipeline_status, validate against allowed values, default to tentative
	pipelineStatus := "tentative"
	if ps, ok := data["pipeline_status"].(string); ok && ps != "" {
		switch ps {
		case "tentative", "strong", "sureshot", "done", "kiv":
			pipelineStatus = ps
		}
	}

	id := uuid.New()
	query := `INSERT INTO plans (id, invite_id, ir_id, ul1, ul2, quoted_amount, expected_uvs, remarks, pipeline_status, created_at, updated_at)
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $10)`

	_, err := tx.Exec(ctx, query, id, inviteUUID, irID, ul1, ul2, quotedAmount, expectedUVs, remarks, pipelineStatus, activityDate)
	if err != nil {
		return err
	}

	// Increment plans_shown for the plan owner
	updateUserQuery := `UPDATE users SET plans_shown = plans_shown + 1, updated_at = now() WHERE ir_id = $1`
	_, err = tx.Exec(ctx, updateUserQuery, irID)

	return err
}

func (s *DailyUpdateService) updatePlanInTx(ctx context.Context, tx pgx.Tx, activity models.DailyUpdateActivityRequest) error {
	if activity.ID == "" {
		return errors.New("id required for update")
	}

	planID, err := uuid.Parse(activity.ID)
	if err != nil {
		return fmt.Errorf("invalid plan id")
	}

	updateClauses := []string{}
	args := []interface{}{}
	argNum := 1

	data := activity.Data

	if ul1, ok := data["ul1"].(string); ok && ul1 != "" {
		updateClauses = append(updateClauses, fmt.Sprintf("ul1 = $%d", argNum))
		args = append(args, ul1)
		argNum++
	}

	if ul2, ok := data["ul2"].(string); ok && ul2 != "" {
		updateClauses = append(updateClauses, fmt.Sprintf("ul2 = $%d", argNum))
		args = append(args, ul2)
		argNum++
	}

	if quotedAmount, ok := data["quoted_amount"].(string); ok && quotedAmount != "" {
		updateClauses = append(updateClauses, fmt.Sprintf("quoted_amount = $%d", argNum))
		args = append(args, quotedAmount)
		argNum++
	}

	if euv, ok := data["expected_uvs"].(float64); ok {
		updateClauses = append(updateClauses, fmt.Sprintf("expected_uvs = $%d", argNum))
		args = append(args, euv)
		argNum++
	}

	if remarks, ok := data["remarks"].(string); ok {
		updateClauses = append(updateClauses, fmt.Sprintf("remarks = $%d", argNum))
		args = append(args, remarks)
		argNum++
	}

	if ps, ok := data["pipeline_status"].(string); ok && ps != "" {
		updateClauses = append(updateClauses, fmt.Sprintf("pipeline_status = $%d", argNum))
		args = append(args, ps)
		argNum++
	}

	if len(updateClauses) == 0 {
		return nil
	}

	updateClauses = append(updateClauses, fmt.Sprintf("updated_at = now()"))
	args = append(args, planID)

	query := fmt.Sprintf("UPDATE plans SET %s WHERE id = $%d", buildUpdateClause(updateClauses), argNum)
	_, err = tx.Exec(ctx, query, args...)
	return err
}

func (s *DailyUpdateService) deletePlanInTx(ctx context.Context, tx pgx.Tx, activity models.DailyUpdateActivityRequest) error {
	if activity.ID == "" {
		return errors.New("id required for delete")
	}

	planID, err := uuid.Parse(activity.ID)
	if err != nil {
		return fmt.Errorf("invalid plan id")
	}

	_, err = tx.Exec(ctx, "DELETE FROM plans WHERE id = $1", planID)
	return err
}

func buildUpdateClause(clauses []string) string {
	result := ""
	for i, clause := range clauses {
		if i > 0 {
			result += ", "
		}
		result += clause
	}
	return result
}

func extractOptionalString(data map[string]interface{}, key string) *string {
	if val, ok := data[key]; ok {
		if strVal, ok := val.(string); ok && strVal != "" {
			return &strVal
		}
	}
	return nil
}
