package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/Surajpragallapati03/activity-tracker/backend/internal/models"
)

type FGInviteRepository struct {
	db *pgxpool.Pool
}

func NewFGInviteRepository(db *pgxpool.Pool) *FGInviteRepository {
	return &FGInviteRepository{db: db}
}

func (r *FGInviteRepository) Create(ctx context.Context, fg *models.FGInvite) error {
	query := `
		INSERT INTO fg_invites (id, plan_id, meeting_date, meeting_time, mode)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING created_at, updated_at
	`

	return r.db.QueryRow(ctx, query, fg.ID, fg.PlanID, fg.MeetingDate, fg.MeetingTime, fg.Mode).
		Scan(&fg.CreatedAt, &fg.UpdatedAt)
}

func (r *FGInviteRepository) GetByPlanID(ctx context.Context, planID uuid.UUID) (*models.FGInvite, error) {
	query := `
		SELECT id, plan_id, meeting_date, meeting_time, mode, created_at, updated_at
		FROM fg_invites
		WHERE plan_id = $1
	`

	fg := &models.FGInvite{}
	err := r.db.QueryRow(ctx, query, planID).Scan(
		&fg.ID,
		&fg.PlanID,
		&fg.MeetingDate,
		&fg.MeetingTime,
		&fg.Mode,
		&fg.CreatedAt,
		&fg.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return fg, nil
}

func (r *FGInviteRepository) UpdateByPlanID(ctx context.Context, planID uuid.UUID, meetingDate time.Time, meetingTime *time.Time, mode string) (*models.FGInvite, error) {
	query := `
		UPDATE fg_invites
		SET meeting_date = $1, meeting_time = $2, mode = $3, updated_at = now()
		WHERE plan_id = $4
		RETURNING id, plan_id, meeting_date, meeting_time, mode, created_at, updated_at
	`

	fg := &models.FGInvite{}
	err := r.db.QueryRow(ctx, query, meetingDate, meetingTime, mode, planID).Scan(
		&fg.ID,
		&fg.PlanID,
		&fg.MeetingDate,
		&fg.MeetingTime,
		&fg.Mode,
		&fg.CreatedAt,
		&fg.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, pgx.ErrNoRows
		}
		return nil, err
	}

	return fg, nil
}

func (r *FGInviteRepository) DeleteByPlanID(ctx context.Context, planID uuid.UUID) error {
	cmdTag, err := r.db.Exec(ctx, "DELETE FROM fg_invites WHERE plan_id = $1", planID)
	if err != nil {
		return err
	}

	if cmdTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

func (r *FGInviteRepository) List(ctx context.Context, query *models.ListFGInvitesQuery) ([]models.FGInviteListItem, int64, error) {
	if query.Page < 1 {
		query.Page = 1
	}
	if query.Limit < 1 || query.Limit > models.MaxListLimit {
		query.Limit = 10
	}

	whereClause := "WHERE 1=1"
	args := []interface{}{}
	argNum := 1

	if query.IRID != "" {
		whereClause += fmt.Sprintf(" AND p.ir_id = $%d", argNum)
		args = append(args, normalizeIRID(query.IRID))
		argNum++
	}

	if query.StartDate != "" {
		whereClause += fmt.Sprintf(" AND f.meeting_date >= $%d::date", argNum)
		args = append(args, query.StartDate)
		argNum++
	}

	if query.EndDate != "" {
		whereClause += fmt.Sprintf(" AND f.meeting_date <= $%d::date", argNum)
		args = append(args, query.EndDate)
		argNum++
	}

	if len(query.AccessibleIRIDs) > 0 {
		whereClause += fmt.Sprintf(" AND p.ir_id = ANY($%d)", argNum)
		args = append(args, query.AccessibleIRIDs)
		argNum++
	}

	// Enforce ownership consistency: plan.ir_id == invite.ir_id == info.ir_id
	whereClause += " AND p.ir_id = i.ir_id AND i.ir_id = info.ir_id"

	fromClause := `FROM fg_invites f
		JOIN plans p ON p.id = f.plan_id
		JOIN invites i ON i.id = p.invite_id
		JOIN infos info ON info.id = i.info_id
		LEFT JOIN users u ON u.ir_id = p.ir_id`

	countQuery := "SELECT COUNT(*) " + fromClause + " " + whereClause
	var total int64
	if err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (query.Page - 1) * query.Limit
	sqlQuery := fmt.Sprintf(`SELECT f.id, f.plan_id, p.ir_id, u.name AS owner_name, info.prospect_name, f.meeting_date, f.meeting_time, f.mode
		%s %s ORDER BY f.meeting_date ASC, f.meeting_time ASC, f.id ASC LIMIT $%d OFFSET $%d`, fromClause, whereClause, argNum, argNum+1)
	listArgs := append(args, query.Limit, offset)

	rows, err := r.db.Query(ctx, sqlQuery, listArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := []models.FGInviteListItem{}
	for rows.Next() {
		var meetingDate time.Time
		var meetingTime *time.Time
		item := models.FGInviteListItem{}

		err := rows.Scan(
			&item.ID,
			&item.PlanID,
			&item.IRID,
			&item.OwnerName,
			&item.ProspectName,
			&meetingDate,
			&meetingTime,
			&item.Mode,
		)
		if err != nil {
			return nil, 0, err
		}

		item.MeetingDate = meetingDate.Format("2006-01-02")
		if meetingTime != nil {
			t := meetingTime.Format("15:04:05")
			item.MeetingTime = &t
		}

		items = append(items, item)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	return items, total, nil
}
