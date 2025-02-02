package rest

type Handler struct {
	User            UserHandler
	Auth            AuthHandler
	Question        QuestionHandler
	ApplicationInfo ApplicationInfoHandler
	NisitInfo       NisitInfoHandler
	Interview       InterviewHandler
}

func ProvideHandler(
	user UserHandler,
	auth AuthHandler,
	question QuestionHandler,
	applicationInfo ApplicationInfoHandler,
	nisitInfoHandler NisitInfoHandler,
	interviewHandler InterviewHandler,
) *Handler {
	return &Handler{
		User:            user,
		Auth:            auth,
		Question:        question,
		ApplicationInfo: applicationInfo,
		NisitInfo:       nisitInfoHandler,
		Interview:       interviewHandler,
	}
}
