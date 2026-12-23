package routers

import (
	"github.com/daberpro/wargareport-go-backend/internals/controllers"
	"github.com/daberpro/wargareport-go-backend/internals/repositories"
	"github.com/daberpro/wargareport-go-backend/internals/services"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func InitUserRouter(router *gin.Engine, dbconn *pgxpool.Pool) {

	ur := repositories.NewUserRepository(dbconn)
	us := services.NewUserService(ur)
	uc := controllers.NewUserController(us)

	route := router.Group("/users")
	route.GET("", uc.GetAllUsers)
	route.GET("", uc.GetUserById)
	route.DELETE("", uc.DeleteUserById)
	route.POST("", uc.RegisterNewUser)
	route.PATCH("", uc.UpdateUserById)

}
