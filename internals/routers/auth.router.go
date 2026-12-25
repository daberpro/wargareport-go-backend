package routers

import (
	"os"

	"github.com/daberpro/wargareport-go-backend/internals/controllers"
	"github.com/daberpro/wargareport-go-backend/internals/repositories"
	"github.com/daberpro/wargareport-go-backend/internals/services"
)

func InitAuthRouter(globalRouterConfig *GlobalRouterConfig) {

	acr := repositories.NewAccountRepository()
	ses := repositories.NewSessionRepository(globalRouterConfig.dbconn)
	acs := services.NewAccountService(acr, globalRouterConfig.dbconn)
	aus := services.NewAuthService(ses)
	authHandler := controllers.NewAuthController(aus, acs, os.Getenv("JWT_SECRET"), os.Getenv("JWT_ISSUER"))

	route := globalRouterConfig.router.Group("/auth")
	route.POST("/login", authHandler.Login)

}
