package routes

import (
	"orrbi/config"
	"orrbi/config/db"

	"orrbi/internal/features/analytics"
	"orrbi/internal/features/auth"
	"orrbi/internal/features/candidate"
	"orrbi/internal/features/catalog"
	"orrbi/internal/features/company"
	cvbuilder "orrbi/internal/features/cv_builder"
	"orrbi/internal/features/form"
	joboffer "orrbi/internal/features/job_offer"
	"orrbi/internal/features/match"
	"orrbi/internal/features/postulation"
	"orrbi/internal/features/staff"
	"orrbi/internal/features/storage"
	"orrbi/internal/shared/embeddings"
	"orrbi/internal/shared/middleware"
	"orrbi/internal/shared/utils"
	"os"

	"github.com/gin-gonic/gin"
)

var (
	maker         *utils.PasetoMaker
	analyticsUc   analytics.Service
	authUc        auth.Service
	candidateUc   candidate.Service
	catalogUc     catalog.Service
	companyUc     company.Service
	cvBuilderUc   cvbuilder.Service
	formUc        form.Service
	jobOfferUc    joboffer.Service
	matchUc       match.Service
	postulationUc postulation.Service
	staffUc       staff.Service
	storageUc     storage.Service
)

func Init() {
	rd := config.Rdb
	maker = utils.NewPasetoMaker()

	frontendURL := os.Getenv("HOST_URL_PROD")
	if frontendURL == "" {
		frontendURL = "http://localhost:3000"
	}

	anRp := analytics.NewPostgresRepository(db.DB)
	analyticsUc = analytics.NewUseCase(anRp, rd)

	aRp := auth.NewPostgresRepository(db.DB)
	authUc = auth.NewUseCase(aRp, rd, maker, frontendURL)

	cRp := candidate.NewPostgresRepository(db.DB)
	candidateUc = candidate.NewUseCase(cRp, rd, embeddings.DefaultQueue)

	catRp := catalog.NewPostgresRepository(db.DB)
	catalogUc = catalog.NewUseCase(catRp, rd)

	compRp := company.NewPostgresRepository(db.DB)
	companyUc = company.NewUseCase(compRp, rd)

	cvRp := cvbuilder.NewPostgresRepository(db.DB)
	cvBuilderUc = cvbuilder.NewUseCase(cvRp, rd)

	fRp := form.NewPostgresRepository(db.DB)
	formUc = form.NewUseCase(fRp)

	joRp := joboffer.NewPostgresRepository(db.DB)
	jobOfferUc = joboffer.NewUseCase(joRp, embeddings.DefaultQueue)

	mRp := match.NewPostgresRepository(db.DB)
	matchUc = match.NewUseCase(mRp)

	pRp := postulation.NewPostgresRepository(db.DB)
	postulationUc = postulation.NewUseCase(pRp)

	staffRp := staff.NewPostgresRepository(db.DB)
	staffUc = staff.NewUseCase(staffRp, rd, maker, frontendURL, embeddings.DefaultQueue)

	stRp := storage.NewPostgresRepository(db.DB)
	storageUc = storage.NewUseCase(stRp)
}

func MatchService() match.Service {
	return matchUc
}

func authMiddleware() gin.HandlerFunc {
	return middleware.AuthMiddleware(maker, config.Rdb)
}

func optionalAuthMiddleware() gin.HandlerFunc {
	return middleware.OptionalAuthMiddleware(maker, config.Rdb)
}

func preAuthMiddleware() gin.HandlerFunc {
	return middleware.PreAuthMiddleware(config.Rdb)
}

func oneTimeTokenMiddleware(purpose string) gin.HandlerFunc {
	return middleware.OneTimeTokenMiddleware(maker, config.Rdb, purpose)
}

func requireRolesMiddleware(roles ...string) gin.HandlerFunc {
	return middleware.RequireRoles(db.DB, config.Rdb, roles...)
}

func optionalRoleMiddleware() gin.HandlerFunc {
	return middleware.OptionalResolveRole(db.DB, config.Rdb)
}

func idempotencyMiddleware() gin.HandlerFunc {
	return middleware.IdempotencyMiddleware(config.Rdb)
}
