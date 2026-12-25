package routers

import (
	"os"

	"github.com/daberpro/wargareport-go-backend/internals/middlewares"
	"github.com/daberpro/wargareport-go-backend/internals/repositories"
	"github.com/daberpro/wargareport-go-backend/internals/services"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type GlobalRouterConfig struct {
	router         *gin.Engine
	dbconn         *pgxpool.Pool
	authMiddleware gin.HandlerFunc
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
	}

	InitAuthRouter(&config)
	InitAccountRouter(&config)
	InitUserRouter(&config)

}
