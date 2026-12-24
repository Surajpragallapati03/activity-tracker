package models

import (
	"time"

	"github.com/google/uuid"
)

type Info struct {
	ID           uuid.UUID `json:"id"`
	IRID         string    `json:"ir_id"`
	ProspectName string    `json:"prospect_name"`
	Phone        *string   `json:"phone"`
	Response     *string   `json:"response"`
	Status       *string   `json:"status"`
	Remarks      *string   `json:"remarks"`
	CreatedBy    uuid.UUID `json:"created_by"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	OwnerName    *string   `json:"owner_name,omitempty"`
}

type CreateInfoRequest struct {
	IRID         string  `json:"ir_id" binding:"required"`
	ProspectName string  `json:"prospect_name" binding:"required"`
	Phone        *string `json:"phone"`
	Response     *string `json:"response"`
	Status       *string `json:"status"`
	Remarks      *string `json:"remarks"`
	CreatedBy    string  `json:"created_by" binding:"required"`
}

type UpdateInfoRequest struct {
	IRID         string  `json:"ir_id"`
	ProspectName string  `json:"prospect_name"`
	Phone        *string `json:"phone"`
	Response     *string `json:"response"`
	Status       *string `json:"status"`
	Remarks      *string `json:"remarks"`
}

type ListInfosQuery struct {
	Page      int      `form:"page"`
	Limit     int      `form:"limit"`
	Search    string   `form:"search"`
	IRID      string   `form:"ir_id"`
	Status    string   `form:"status"`
	Response  string   `form:"response"`
	StartDate string   `form:"start_date"`
	EndDate   string   `form:"end_date"`
	// AccessibleIRIDs is set by the handler (never bound from the query
	// string) after an authorization check, to scope non-admin results in
	// SQL before COUNT/pagination. nil means unrestricted (admin).
	AccessibleIRIDs []string `form:"-"`
}

type ListInfosResponse struct {
	Data  []Info `json:"data"`
	Total int64  `json:"total"`
	Page  int    `json:"page"`
	Limit int    `json:"limit"`
}

// Canonical Info status values. Response drives the default; the user may
// manually override to any of these three.
const (
	InfoStatusInvite    = "invite"
	InfoStatusPreinvite = "preinvite"
	InfoStatusReinfo    = "reinfo"
)

// DefaultInfoStatusForResponse returns the mapped default status for a
// Response code (A/AB/B/BC/C). Response must already be validated;
// unrecognized values return "".
func DefaultInfoStatusForResponse(response string) string {
	switch response {
	case "A", "AB":
		return InfoStatusInvite
	case "B":
		return InfoStatusPreinvite
	case "BC", "C":
		return InfoStatusReinfo
	default:
		return ""
	}
}

// IsValidInfoStatus reports whether status is one of the three canonical
// Info status values.
func IsValidInfoStatus(status string) bool {
	switch status {
	case InfoStatusInvite, InfoStatusPreinvite, InfoStatusReinfo:
		return true
	default:
		return false
	}
}
