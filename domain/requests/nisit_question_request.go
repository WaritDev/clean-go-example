package requests

type NisitQuestionCommentAndScoreRequest struct {
	Comment string `json:"comment"`
	Score   int    `json:"score"`
}
