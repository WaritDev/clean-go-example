package requests

type CreateQuestionRequest struct {
	Question           string `json:"question"`
	QuestionType       string `json:"question_type"`
	ExpectedAns        string `json:"expected_ans"`
	QuestionDifficulty string `json:"question_difficulty"`
}

type EditQuestionRequest struct {
	ID                 string `json:"id"`
	Question           string `json:"question"`
	QuestionType       string `json:"question_type"`
	ExpectedAns        string `json:"expected_ans"`
	QuestionDifficulty string `json:"question_difficulty"`
}

type FilterQuestion struct {
	Keyword            string `json:"keyword"`
	QuestionType       string `json:"question_type"`
	QuestionDifficulty string `json:"question_difficulty"`
	SortBy             string `json:"sort_by"`
	SortOrder          string `json:"sort_order"`
}
