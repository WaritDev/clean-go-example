package rest

type Handler struct {
	User     UserHandler
	Question QuestionHandler
}

func ProvideHandler(
	user UserHandler, question QuestionHandler,
) *Handler {
	return &Handler{
		User:     user,
		Question: question,
	}
}
