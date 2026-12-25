package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func InitSessionRouter(router *gin.Engine, dbconn *pgxpool.Pool) {

	// route := router.Group("/session")

}
