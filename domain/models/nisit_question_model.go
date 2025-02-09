package models

type NisitQuestion struct {
	Id          string `json:"id" db:"id"`
	Nisit_id    string `json:"nisit_id" db:"nisit_id"`
	Question_id string `json:"question_id" db:"question_id"`
	Score       int    `json:"score" db:"score"`
	Answer      string `json:"answer" db:"answer"`
	Comment     string `json:"comment" db:"comment"`
}
