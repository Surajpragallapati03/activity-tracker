package models

// MaxListLimit is the shared upper bound for the `limit` query param on every
// paginated list endpoint. Frontend cross-referencing calls (owner pickers,
// Pipeline Updates, Plan Scheduler, KIV) request limit=1000 to pull "all"
// authorized rows; this must stay >= that or those lookups silently truncate.
const MaxListLimit = 1000
