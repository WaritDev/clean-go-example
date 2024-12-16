package responses

type ApplicationInfoResponse struct {
	ID						string	`json:"id"`
	Grade					float64	`json:"grade"`
	Expected				string 	`json:"expected"`
	WhyCnc					string 	`json:"whyCnc"`
	MBTI					string 	`json:"mbti"`
	Clubs					string 	`json:"clubs"`
	Tools					string 	`json:"tools"`
	Projects				string 	`json:"projects"`
	Interests				string	`json:"interest"`
	Hobbies					string	`json:"hobbies"`
	NisitYearParticipated	int		`json:"nisitYearParticipated"`
	Transcript				string	`json:"transcript"`
	CreatedAt				string	`json:"createdAt"`
	UpdatedAt				string	`json:"updatedAt"`
}