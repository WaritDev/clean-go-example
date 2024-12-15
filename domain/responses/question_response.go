package responses

type QuestionResponse struct {
	ID                 string `json:"id"`
	Question           string `json:"question"`
	QuestionType       string `json:"question_type"`
	ExpectedAns        string `json:"expected_ans"`
	QuestionDifficulty string `json:"question_difficulty"`
	NumberOfUsage      int    `json:"number_of_usage"`
}
