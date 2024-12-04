package models

type Question struct {
	ID                 string  `json:"id" db:"id"`
	Question           string  `json:"question" db:"question"`
	QuestionType       string  `json:"question_type" db:"question_type"`
	ExpectedAns        string  `json:"expected_ans" db:"expected_ans"`
	QuestionDifficulty string  `json:"question_difficulty" db:"question_difficulty"`
	NumberOfUsage      int     `json:"number_of_usage" db:"number_of_usage"`
}
