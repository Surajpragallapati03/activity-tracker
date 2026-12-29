package models

import (
	"time"

	"github.com/google/uuid"
)

type FGInvite struct {
	ID          uuid.UUID  `json:"id"`
	PlanID      uuid.UUID  `json:"plan_id"`
	MeetingDate time.Time  `json:"meeting_date"`
	MeetingTime *time.Time `json:"meeting_time"`
	Mode        string     `json:"mode"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// FGInviteBrief is embedded on Plan responses (fg_invite: object or null).
type FGInviteBrief struct {
	ID          uuid.UUID `json:"id"`
	MeetingDate string    `json:"meeting_date"`
	MeetingTime *string   `json:"meeting_time"`
	Mode        string    `json:"mode"`
}

func (f *FGInvite) ToBrief() *FGInviteBrief {
	var meetingTime *string
	if f.MeetingTime != nil {
		t := f.MeetingTime.Format("15:04:05")
		meetingTime = &t
	}

	return &FGInviteBrief{
		ID:          f.ID,
		MeetingDate: f.MeetingDate.Format("2006-01-02"),
		MeetingTime: meetingTime,
		Mode:        f.Mode,
	}
}

// FGInviteRequest is the body shape for both create and update: a full
// replace, not a partial update (meeting_time: null clears the time).
type FGInviteRequest struct {
	MeetingDate string  `json:"meeting_date" binding:"required"`
	MeetingTime *string `json:"meeting_time"`
	Mode        string  `json:"mode" binding:"required,oneof=virtual physical"`
}

// FGInviteListItem is the GET /fg-invites row shape, pre-joined server-side
// so the scheduler never needs a client-side join against infos/invites/users.
type FGInviteListItem struct {
	ID           uuid.UUID `json:"id"`
	PlanID       uuid.UUID `json:"plan_id"`
	IRID         string    `json:"ir_id"`
	OwnerName    *string   `json:"owner_name,omitempty"`
	ProspectName string    `json:"prospect_name"`
	MeetingDate  string    `json:"meeting_date"`
	MeetingTime  *string   `json:"meeting_time"`
	Mode         string    `json:"mode"`
}

type ListFGInvitesQuery struct {
	Page      int    `form:"page"`
	Limit     int    `form:"limit"`
	IRID      string `form:"ir_id"`
	StartDate string `form:"start_date"`
	EndDate   string `form:"end_date"`
	// AccessibleIRIDs is set by the handler (never bound from the query
	// string) after an authorization check, to scope non-admin results in
	// SQL before COUNT/pagination. nil means unrestricted (admin).
	AccessibleIRIDs []string `form:"-"`
}

type ListFGInvitesResponse struct {
	Data  []FGInviteListItem `json:"data"`
	Total int64              `json:"total"`
	Page  int                `json:"page"`
	Limit int                `json:"limit"`
}
