package models

type DailyUpdateRequest struct {
	Date       string `json:"date" binding:"required"` // YYYY-MM-DD
	TargetIRID string `json:"target_ir_id"`            // IR ID of the activity owner
	Infos      []DailyUpdateActivityRequest `json:"infos"`
	Invites    []DailyUpdateActivityRequest `json:"invites"`
	Plans      []DailyUpdateActivityRequest `json:"plans"`
}

type DailyUpdateActivityRequest struct {
	ID     string                 `json:"id"`     // Empty for new activities
	Type   string                 `json:"type"`   // "info", "invite", "plan"
	Action string                 `json:"action"` // "create", "update", "delete"
	Data   map[string]interface{} `json:"data"`
}

type DailyUpdateResponse struct {
	Date     string `json:"date"`
	Infos    []Info `json:"infos"`
	Invites  []InviteResponse `json:"invites"`
	Plans    []Plan `json:"plans"`
}

type DailyUpdateSummary struct {
	Date      string `json:"date"`
	InfoCount int    `json:"info_count"`
	InviteCount int  `json:"invite_count"`
	PlanCount  int   `json:"plan_count"`
	Total     int    `json:"total"`
}

type GetDailyUpdateRequest struct {
	Date       string `form:"date" binding:"required"` // YYYY-MM-DD
	TargetIRID string `form:"target_ir_id"`            // IR ID of the activity owner (optional, defaults to current user)
}
