package handler

import (
	"github.com/cnc-csku/recruiting-web-backend/configs"
	"github.com/cnc-csku/recruiting-web-backend/domain/usecases"
	"github.com/cnc-csku/recruiting-web-backend/internal/adapters/pgsql"
	"github.com/cnc-csku/recruiting-web-backend/internal/adapters/rest"
	"github.com/cnc-csku/recruiting-web-backend/internal/infrastructure/storage"
	"github.com/jmoiron/sqlx"
)

func InitialHandler(db *sqlx.DB, s3Client storage.S3Client, cfg *configs.Config) *rest.Handler {
	userRepo := pgsql.NewUserMySQLRepository(db)
	userService := usecases.NewUserService(userRepo, cfg)
	userHandler := rest.NewUserHandler(userService)

	authService := usecases.NewAuthService(cfg, userRepo)
	authHandler := rest.NewAuthHandler(authService)

	questionRepo := pgsql.NewQuestionSQLRepository(db)
	questionService := usecases.NewQuestionService(questionRepo)
	questionHandler := rest.NewQuestionHandler(questionService)

	applicationInfoRepo := pgsql.NewApplicationInfoMySQLRepository(db)
	applicationInfoService := usecases.NewApplicationInfoService(applicationInfoRepo)
	applicationInfoHandler := rest.NewApplicationHandler(applicationInfoService)

	nisitInfoRepo := pgsql.NewNisitInfoPostgreSQLRepository(db)
	nisitInfoService := usecases.NewNisitInfoService(nisitInfoRepo, applicationInfoRepo, s3Client, cfg)
	nisitInfoHandler := rest.NewNisitInfoHandler(nisitInfoService)

	interviewRepo := pgsql.NewInterviewPGSQLRepository(db)
	interviewService := usecases.NewInterviewService(interviewRepo)
	interviewHandler := rest.NewInterviewHandler(interviewService)

	nisitQuestionRepo := pgsql.NewNisitQuestionSQLRepository(db)
	nisitQuestionService := usecases.NewNisitQuestionServide(nisitQuestionRepo, questionRepo, nisitInfoRepo)
	nisitQuestionHandler := rest.NewNisitQuestionHandler(nisitQuestionService)

	scheduleRepo := pgsql.NewSchedulePGSQLRepository(db)
	scheduleService := usecases.NewScheduleService(scheduleRepo)
	scheduleHandler := rest.NewScheduleHandler(scheduleService)

	interviewParticipantRepo := pgsql.NewInterviewParticipantsDB(db)
	interviewParticipantService := usecases.NewInterviewParticipantService(interviewParticipantRepo, nisitInfoRepo, interviewRepo, s3Client)
	interviewParticipantHandler := rest.NewInterviewParticipantHandler(interviewParticipantService)

	handler := rest.ProvideHandler(userHandler, authHandler, questionHandler, applicationInfoHandler, nisitInfoHandler, interviewHandler, scheduleHandler, nisitQuestionHandler, interviewParticipantHandler)

	return handler
}
