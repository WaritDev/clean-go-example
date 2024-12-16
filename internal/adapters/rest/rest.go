package rest

type Handler struct {
	User UserHandler
	Auth AuthHandler
	Question QuestionHandler
}

func ProvideHandler(
	user UserHandler,
	auth AuthHandler,
	question QuestionHandler,
) *Handler {
	return &Handler{
		User: user,
		Auth: auth,
		Question: question,
	}
}
