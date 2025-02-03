package responses

type NisitQuestionResponse struct {
	ID                 string  `db:"id" json:"id"`
	Question           string  `db:"question" json:"question"`
	QuestionType       string  `db:"question_type" json:"question_type"`
	ExpectedAns        string  `db:"expected_ans" json:"expected_ans"`
	QuestionDifficulty string  `db:"question_difficulty" json:"question_difficulty"`
	Score              float32 `db:"score" json:"score"`
	Comment            string  `db:"comment" json:"comment"`
}