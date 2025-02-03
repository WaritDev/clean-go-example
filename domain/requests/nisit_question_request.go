package requests

type NisitQuestionCommentRequest struct {
	Comment string `json:"comment"`
}

type NisitQuestionScoreRequest struct {
	Score int `json:"score"`
}
