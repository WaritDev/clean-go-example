package responses

type ScheduleResponse struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Time   string `json:"time"`
	Status string `json:"status"`
}
