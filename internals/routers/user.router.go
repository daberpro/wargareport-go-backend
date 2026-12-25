package routers

import (
	"github.com/daberpro/wargareport-go-backend/internals/controllers"
	"github.com/daberpro/wargareport-go-backend/internals/repositories"
	"github.com/daberpro/wargareport-go-backend/internals/services"
)

func InitCitizenRouter(grc *GlobalRouterConfig) {

	ur := repositories.NewCitizenRepository(grc.dbconn)
	ar := repositories.NewAccountRepository(grc.dbconn)
	us := services.NewCitizenService(ur)
	as := services.NewAccountService(ar)
	uc := controllers.NewCitizenController(us, as)

	route := grc.router.Group("/users")
	route.POST("/register", uc.RegisterNewCitizen)

	protected := route.Group("")
	{
		protected.Use(grc.authMiddleware)

		protected.GET("", grc.allowAdminOnlyMiddleware, uc.GetAllCitizens)
		protected.GET("/:id", grc.allowCitizenAndAdminOnlyMiddleware, uc.GetCitizenById)
		protected.DELETE("/:id", grc.allowCitizenAndAdminOnlyMiddleware, uc.DeleteCitizenById)
		protected.PATCH("/:id", grc.allowCitizenOnlyMiddleware, uc.UpdateCitizenById)
	}

}
