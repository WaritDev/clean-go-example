package requests

type ScheduleCreateRequest struct {
	Title string `json:"title"`
	Time  string `json:"time"`
}
