package responses

type ParticipantTimeResponses struct {
	ID          string `json:"id" db:"id"`
	Name        string `json:"name" db:"name"`
	Email       string `json:"email" db:"email"`
	PictureURL  string `json:"pictureURL" db:"picture"`
	Label       string `json:"label" db:"label"`
	InterviewID string `json:"interview_id" db:"interview_db"`
	StartTime   string `json:"startTime" db:"start_time"`
	EndTime     string `json:"endTime" db:"end_time"`
}
