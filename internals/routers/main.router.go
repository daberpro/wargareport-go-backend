package routers

import (
	"os"

	"github.com/daberpro/wargareport-go-backend/internals/lib/enums"
	"github.com/daberpro/wargareport-go-backend/internals/middlewares"
	"github.com/daberpro/wargareport-go-backend/internals/repositories"
	"github.com/daberpro/wargareport-go-backend/internals/services"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type GlobalRouterConfig struct {
	router                               *gin.Engine
	dbconn                               *pgxpool.Pool
	authMiddleware                       gin.HandlerFunc
	allowCitizenOnlyMiddleware           gin.HandlerFunc
	allowOfficerOnlyMiddleware           gin.HandlerFunc
	allowAdminOnlyMiddleware             gin.HandlerFunc
	allowCitizenAndAdminOnlyMiddleware   gin.HandlerFunc
	allowCitizenAndOfficerOnlyMiddleware gin.HandlerFunc
}

func InitRouters(router *gin.Engine, dbconn *pgxpool.Pool) {

	router.Use(middlewares.CorsMiddlewareBuilder([]string{
		"http://localhost:5173",
	}))

	sessionRepository := repositories.NewSessionRepository(dbconn)
	authService := services.NewAuthService(sessionRepository)

	config := GlobalRouterConfig{
		router: router,
		dbconn: dbconn,
		authMiddleware: middlewares.AuthAccount(
			authService,
			os.Getenv("JWT_SECRET"),
			os.Getenv("JWT_ISSUER"),
		),
		allowCitizenOnlyMiddleware: middlewares.AuthRole(
			enums.UserRoleCitizen,
		),
		allowOfficerOnlyMiddleware: middlewares.AuthRole(
			enums.UserRoleOfficer,
		),
		allowAdminOnlyMiddleware: middlewares.AuthRole(
			enums.UserRoleAdmin,
		),
		allowCitizenAndAdminOnlyMiddleware: middlewares.AuthRole(
			enums.UserRoleAdmin,
			enums.UserRoleCitizen,
		),
		allowCitizenAndOfficerOnlyMiddleware: middlewares.AuthRole(
			enums.UserRoleCitizen,
			enums.UserRoleOfficer,
		),
	}

	InitAuthRouter(&config)
	InitAccountRouter(&config)
	InitCitizenRouter(&config)

}
