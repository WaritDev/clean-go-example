package rest

type Handler struct {
	User            UserHandler
	Auth            AuthHandler
	Question        QuestionHandler
	ApplicationInfo ApplicationInfoHandler
	NisitInfo       NisitInfoHandler
}

func ProvideHandler(
	user UserHandler,
	auth AuthHandler,
	question QuestionHandler,
	applicationInfo ApplicationInfoHandler,
	nisitInfoHandler NisitInfoHandler,
) *Handler {
	return &Handler{
		User:            user,
		Auth:            auth,
		Question:        question,
		ApplicationInfo: applicationInfo,
		NisitInfo:       nisitInfoHandler,
	}
}
