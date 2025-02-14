package models

type InterviewParticipant struct {
	ID          string `json:"id" db:"id"`
	UserID      string `json:"user_id" db:"user_id"`
	InterviewID string `json:"interview_id" db:"interview_id"`
	Role        string `json:"role" db:"role"`
	CreatedAt   string `json:"created_at" db:"created_at"`
	UpdateAt    string `json:"updated_at" db:"updated_at"`
}
