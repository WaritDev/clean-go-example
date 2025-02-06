package models

type NisitQuestion struct {
	id          string `json:"id" db:"id"`
	nisit_id    string `json:"nisit_id" db:"nisit_id"`
	question_id string `json:"question_id" db:"question_id"`
	score       int    `json:"score" db:"score"`
	answer      string `json:"answer db:"answer""`
	comment     string `json:"comment" db:"comment"`
}
