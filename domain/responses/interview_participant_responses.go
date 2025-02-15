package responses

type ParticipantTimeResponses struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	NickName    string `json:"nickName"`
  TypeOfDpm   string `json:"typeOfDpm"`
	PictureURL  string `json:"pictureURL"`
	Label       string `json:"label"`
	InterviewID string `json:"interviewId"`
	StartTime   string `json:"startTime"`
	EndTime     string `json:"endTime"`
}
