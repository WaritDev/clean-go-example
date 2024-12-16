package models

type ApplicationInfo struct {
	ID						string 	`json:"applicationInfoId" db:"id"`
	Grade					float64 `json:"grade" db:"grade"`
	Expected				string 	`json:"expected" db:"expected"`
	WhyCnc					string 	`json:"whyCnc" db:"why_cnc"`
	MBTI					string 	`json:"mbti" db:"mbti"`
	Clubs					string 	`json:"clubs" db:"clubs"`
	Tools					string 	`json:"tools" db:"tools"`
	Projects				string 	`json:"projects" db:"projects"`
	Interests				string 	`json:"interest" db:"interests"`
	Hobbies					string	`json:"hobbies" db:"hobbies"`
	NisitYearParticipated	int    	`json:"nisitYearParticipated" db:"nisit_year_participated"`
	Transcript				string	`json:"transcriptURL" db:"transcript_url"`
	CreatedAt				string 	`json:"createdAt" db:"created_at"`
	UpdatedAt				string 	`json:"updatedAt" db:"updated_at"`
}