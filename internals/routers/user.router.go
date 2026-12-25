package routers

import (
	"github.com/daberpro/wargareport-go-backend/internals/controllers"
	"github.com/daberpro/wargareport-go-backend/internals/repositories"
	"github.com/daberpro/wargareport-go-backend/internals/services"
)

func InitUserRouter(globalRouterConfig *GlobalRouterConfig) {

	ur := repositories.NewUserRepository(globalRouterConfig.dbconn)
	ar := repositories.NewAccountRepository(globalRouterConfig.dbconn)
	us := services.NewUserService(ur)
	as := services.NewAccountService(ar)
	uc := controllers.NewUserController(us, as)

	route := globalRouterConfig.router.Group("/users")
	route.POST("/register", uc.RegisterNewUser)

	protected := route.Group("")
	{
		protected.Use(globalRouterConfig.authMiddleware)
		protected.GET("", uc.GetAllUsers)
		protected.GET("/:id", uc.GetUserById)
		protected.DELETE("/:id", uc.DeleteUserById)
		protected.PATCH("/:id", uc.UpdateUserById)
	}

}
