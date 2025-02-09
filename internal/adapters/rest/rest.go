package rest

type Handler struct {
	User            UserHandler
	Auth            AuthHandler
	Question        QuestionHandler
	ApplicationInfo ApplicationInfoHandler
	NisitInfo       NisitInfoHandler
	Interview       InterviewHandler
	Schedule        ScheduleHandler
	NisitQuestion   NisitQuestionHandler
}

func ProvideHandler(
	user UserHandler,
	auth AuthHandler,
	question QuestionHandler,
	applicationInfo ApplicationInfoHandler,
	nisitInfoHandler NisitInfoHandler,
	interviewHandler InterviewHandler,
	scheduleHandler ScheduleHandler,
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
		Schedule:        scheduleHandler,
	}
}
