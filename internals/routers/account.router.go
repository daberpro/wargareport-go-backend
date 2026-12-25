package routers

import (
	"github.com/daberpro/wargareport-go-backend/internals/controllers"
	"github.com/daberpro/wargareport-go-backend/internals/repositories"
	"github.com/daberpro/wargareport-go-backend/internals/services"
)

func InitAccountRouter(globalRouterConfig *GlobalRouterConfig) {

	ar := repositories.NewAccountRepository()
	sr := repositories.NewSessionRepository(globalRouterConfig.dbconn)
	as := services.NewAccountService(ar, globalRouterConfig.dbconn)
	ss := services.NewSessionService(sr)
	ac := controllers.NewAccountController(as, ss)

	route := globalRouterConfig.router.Group("/accounts")
	route.Use(globalRouterConfig.authMiddleware)

	route.DELETE("/logout", ac.LogoutAccount)
}
