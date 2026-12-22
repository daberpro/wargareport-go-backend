package routers

import (
	"github.com/daberpro/warga-report-go-backend/internals/middlewares"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func InitRouters(router *gin.Engine, dbconn *pgxpool.Pool) {

	router.Use(middlewares.CorsMiddlewareBuilder([]string{
		"http://localhost:5173",
	}))

}
