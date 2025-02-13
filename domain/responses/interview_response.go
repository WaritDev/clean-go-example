package responses

type InterviewResponse struct {
	ID        string `json:"id" db:"id"`
	Label     string `json:"label" db:"label"`
	StartTime string `json:"startTime" db:"start_time"`
	EndTime   string `json:"endTime" db:"end_time"`
	Count     int    `json:"count" db:"count"`
	MaxCount  int    `json:"max_count" db:"max_count"`
	Status    string `json:"status" db:"status"`
}
