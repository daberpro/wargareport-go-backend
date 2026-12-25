package main

import (
	"fmt"
	"log"
	"os"

	"github.com/daberpro/wargareport-go-backend/internals/configs"
	"github.com/daberpro/wargareport-go-backend/internals/routers"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	dbconn, err := configs.DBConnection()
	if err != nil {
		log.Println(err.Error())
		return
	}
	defer dbconn.Close()
	log.Println("Database connected")

	router := gin.Default()
	routers.InitRouters(router, dbconn)

	if err := router.Run(fmt.Sprintf("localhost:%s", os.Getenv("APP_PORT"))); err != nil {
		fmt.Println(err.Error())
	}
}
