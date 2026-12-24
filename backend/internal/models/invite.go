package models

import (
	"time"

	"github.com/google/uuid"
)

type Invite struct {
	ID           uuid.UUID  `json:"id"`
	InfoID       uuid.UUID  `json:"info_id"`
	IRID         string     `json:"ir_id"`
	MeetingDate  *time.Time `json:"meeting_date"`
	MeetingTime  *time.Time `json:"meeting_time"`
	Mode         *string    `json:"mode"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	OwnerName    *string    `json:"owner_name,omitempty"`
	PlanID       *uuid.UUID `json:"plan_id,omitempty"`
}

type InviteResponse struct {
	ID          uuid.UUID  `json:"id"`
	InfoID      uuid.UUID  `json:"info_id"`
	IRID        string     `json:"ir_id"`
	MeetingDate *string    `json:"meeting_date"`
	MeetingTime *string    `json:"meeting_time"`
	Mode        *string    `json:"mode"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	OwnerName   *string    `json:"owner_name,omitempty"`
	PlanID      *uuid.UUID `json:"plan_id,omitempty"`
}

type CreateInviteRequest struct {
	InfoID      string  `json:"info_id" binding:"required"`
	IRID        string  `json:"ir_id" binding:"required"`
	MeetingDate *string `json:"meeting_date"`
	MeetingTime *string `json:"meeting_time"`
	Mode        *string `json:"mode"`
}

type UpdateInviteRequest struct {
	MeetingDate *string `json:"meeting_date"`
	MeetingTime *string `json:"meeting_time"`
	Mode        *string `json:"mode"`
}

type UpdateInviteRequestWithTime struct {
	MeetingDate *time.Time
	MeetingTime *time.Time
	Mode        *string
}

type ListInvitesQuery struct {
	Page      int      `form:"page"`
	Limit     int      `form:"limit"`
	InfoID    string   `form:"info_id"`
	IRID      string   `form:"ir_id"`
	StartDate string   `form:"start_date"`
	EndDate   string   `form:"end_date"`
	// AccessibleIRIDs is set by the handler (never bound from the query
	// string) after an authorization check, to scope non-admin results in
	// SQL before COUNT/pagination. nil means unrestricted (admin).
	AccessibleIRIDs []string `form:"-"`
}

type ListInvitesResponse struct {
	Data  []InviteResponse `json:"data"`
	Total int64            `json:"total"`
	Page  int              `json:"page"`
	Limit int              `json:"limit"`
}

type CreateInviteWithDKDRequest struct {
	IRID         string  `json:"ir_id" binding:"required"`
	ProspectName string  `json:"prospect_name" binding:"required"`
	Phone        *string `json:"phone"`
	InfoStatus   *string `json:"info_status"`
	Mode         *string `json:"mode"`
	MeetingDate  *string `json:"meeting_date"`
	MeetingTime  *string `json:"meeting_time"`
}

type InviteWithInfoResponse struct {
	Invite *InviteResponse `json:"invite"`
	Info   *Info           `json:"info"`
}

func (i *Invite) ToResponse() *InviteResponse {
	var meetingDate *string
	if i.MeetingDate != nil {
		date := i.MeetingDate.Format("2006-01-02")
		meetingDate = &date
	}

	var meetingTime *string
	if i.MeetingTime != nil {
		timeStr := i.MeetingTime.Format("15:04:05")
		meetingTime = &timeStr
	}

	return &InviteResponse{
		ID:          i.ID,
		InfoID:      i.InfoID,
		IRID:        i.IRID,
		MeetingDate: meetingDate,
		MeetingTime: meetingTime,
		Mode:        i.Mode,
		CreatedAt:   i.CreatedAt,
		UpdatedAt:   i.UpdatedAt,
		OwnerName:   i.OwnerName,
		PlanID:      i.PlanID,
	}
}
