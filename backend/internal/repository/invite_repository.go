package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/Surajpragallapati03/activity-tracker/backend/internal/models"
)

type InviteRepository struct {
	db *pgxpool.Pool
}

func NewInviteRepository(db *pgxpool.Pool) *InviteRepository {
	return &InviteRepository{db: db}
}

func (r *InviteRepository) Create(ctx context.Context, invite *models.Invite) error {
	invite.IRID = normalizeIRID(invite.IRID)

	query := `
		INSERT INTO invites (info_id, ir_id, meeting_date, meeting_time, mode)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(ctx, query,
		invite.InfoID,
		invite.IRID,
		invite.MeetingDate,
		invite.MeetingTime,
		invite.Mode,
	).Scan(&invite.ID, &invite.CreatedAt, &invite.UpdatedAt)

	return err
}

func (r *InviteRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Invite, error) {
	query := `
		SELECT id, info_id, ir_id, meeting_date, meeting_time, mode, created_at, updated_at
		FROM invites
		WHERE id = $1
	`

	invite := &models.Invite{}
	err := r.db.QueryRow(ctx, query, id).Scan(
		&invite.ID,
		&invite.InfoID,
		&invite.IRID,
		&invite.MeetingDate,
		&invite.MeetingTime,
		&invite.Mode,
		&invite.CreatedAt,
		&invite.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return invite, nil
}

func (r *InviteRepository) Update(ctx context.Context, id uuid.UUID, updates *models.UpdateInviteRequestWithTime) error {
	setClauses := []string{}
	args := []interface{}{}
	argNum := 1

	if updates.MeetingDate != nil {
		setClauses = append(setClauses, fmt.Sprintf("meeting_date = $%d", argNum))
		args = append(args, updates.MeetingDate)
		argNum++
	}

	if updates.MeetingTime != nil {
		setClauses = append(setClauses, fmt.Sprintf("meeting_time = $%d", argNum))
		args = append(args, updates.MeetingTime)
		argNum++
	}

	if updates.Mode != nil {
		setClauses = append(setClauses, fmt.Sprintf("mode = $%d", argNum))
		args = append(args, updates.Mode)
		argNum++
	}

	if len(setClauses) == 0 {
		return nil
	}

	setClauses = append(setClauses, "updated_at = now()")

	query := fmt.Sprintf("UPDATE invites SET %s WHERE id = $%d", strings.Join(setClauses, ", "), argNum)
	args = append(args, id)

	cmdTag, err := r.db.Exec(ctx, query, args...)
	if err != nil {
		return err
	}

	if cmdTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

func (r *InviteRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM invites WHERE id = $1`

	cmdTag, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if cmdTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

func (r *InviteRepository) List(ctx context.Context, query *models.ListInvitesQuery) ([]models.Invite, int64, error) {
	whereClause := ""
	args := []interface{}{}
	argNum := 1

	if query.InfoID != "" {
		if whereClause != "" {
			whereClause += " AND"
		} else {
			whereClause = "WHERE"
		}
		whereClause += fmt.Sprintf(" i.info_id = $%d", argNum)
		args = append(args, query.InfoID)
		argNum++
	}

	if query.IRID != "" {
		if whereClause != "" {
			whereClause += " AND"
		} else {
			whereClause = "WHERE"
		}
		whereClause += fmt.Sprintf(" i.ir_id = $%d", argNum)
		args = append(args, normalizeIRID(query.IRID))
		argNum++
	}

	if query.StartDate != "" {
		if whereClause != "" {
			whereClause += " AND"
		} else {
			whereClause = "WHERE"
		}
		whereClause += fmt.Sprintf(" i.meeting_date >= $%d::date", argNum)
		args = append(args, query.StartDate)
		argNum++
	}

	if query.EndDate != "" {
		if whereClause != "" {
			whereClause += " AND"
		} else {
			whereClause = "WHERE"
		}
		whereClause += fmt.Sprintf(" i.meeting_date < ($%d::date + interval '1 day')", argNum)
		args = append(args, query.EndDate)
		argNum++
	}

	if len(query.AccessibleIRIDs) > 0 {
		if whereClause != "" {
			whereClause += " AND"
		} else {
			whereClause = "WHERE"
		}
		whereClause += fmt.Sprintf(" i.ir_id = ANY($%d)", argNum)
		args = append(args, query.AccessibleIRIDs)
		argNum++
	}

	if whereClause == "" {
		whereClause = "WHERE 1=1"
	}

	countQuery := "SELECT COUNT(*) FROM invites i " + whereClause
	var total int64
	err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	offset := (query.Page - 1) * query.Limit
	// LEFT JOIN users resolves the owner's display name (BR-06); LEFT JOIN
	// plans resolves whether this invite already has a linked plan (BR-04).
	// plans.invite_id is NOT NULL UNIQUE, so this join can never multiply rows.
	sqlQuery := fmt.Sprintf(`SELECT i.id, i.info_id, i.ir_id, i.meeting_date, i.meeting_time, i.mode, i.created_at, i.updated_at, u.name AS owner_name, p.id AS plan_id
		FROM invites i
		LEFT JOIN users u ON u.ir_id = i.ir_id
		LEFT JOIN plans p ON p.invite_id = i.id
		%s ORDER BY i.created_at DESC LIMIT $%d OFFSET $%d`, whereClause, argNum, argNum+1)
	listArgs := append(args, query.Limit, offset)

	rows, err := r.db.Query(ctx, sqlQuery, listArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	invites := []models.Invite{}
	for rows.Next() {
		invite := models.Invite{}
		err := rows.Scan(
			&invite.ID,
			&invite.InfoID,
			&invite.IRID,
			&invite.MeetingDate,
			&invite.MeetingTime,
			&invite.Mode,
			&invite.CreatedAt,
			&invite.UpdatedAt,
			&invite.OwnerName,
			&invite.PlanID,
		)
		if err != nil {
			return nil, 0, err
		}
		invites = append(invites, invite)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	return invites, total, nil
}
