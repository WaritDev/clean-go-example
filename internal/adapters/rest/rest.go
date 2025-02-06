package rest

type Handler struct {
	User            UserHandler
	Auth            AuthHandler
	Question        QuestionHandler
	ApplicationInfo ApplicationInfoHandler
	NisitInfo       NisitInfoHandler
	Interview       InterviewHandler
	NisitQuestion   NisitQuestionHandler
}

func ProvideHandler(
	user UserHandler,
	auth AuthHandler,
	question QuestionHandler,
	applicationInfo ApplicationInfoHandler,
	nisitInfoHandler NisitInfoHandler,
	interviewHandler InterviewHandler,
	nisitQuestionHandler NisitQuestionHandler,
) *Handler {
	return &Handler{
		User:            user,
		Auth:            auth,
		Question:        question,
		ApplicationInfo: applicationInfo,
		NisitInfo:       nisitInfoHandler,
		Interview:       interviewHandler,
		NisitQuestion:   nisitQuestionHandler,
	}
}
