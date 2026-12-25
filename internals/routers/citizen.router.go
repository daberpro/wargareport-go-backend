package routers

import (
	"github.com/daberpro/wargareport-go-backend/internals/controllers"
	"github.com/daberpro/wargareport-go-backend/internals/repositories"
	"github.com/daberpro/wargareport-go-backend/internals/services"
)

func InitCitizenRouter(grc *GlobalRouterConfig) {

	ur := repositories.NewCitizenRepository()
	ar := repositories.NewAccountRepository()
	us := services.NewCitizenService(ur, grc.dbconn)
	as := services.NewAccountService(ar, grc.dbconn)
	uc := controllers.NewCitizenController(us, as)

	route := grc.router.Group("/citizens")
	route.POST("/register", uc.RegisterNewCitizen)

	protected := route.Group("")
	{
		protected.Use(grc.authMiddleware)
		protected.GET("", grc.allowAdminOnlyMiddleware, uc.GetAllCitizens)
		protected.GET("/me", grc.allowCitizenAndAdminOnlyMiddleware, uc.GetCitizen)
		protected.DELETE("/me", grc.allowCitizenAndAdminOnlyMiddleware, uc.DeleteCitizen)
		protected.PATCH("/me", grc.allowCitizenOnlyMiddleware, uc.UpdateCitizen)
	}

}
