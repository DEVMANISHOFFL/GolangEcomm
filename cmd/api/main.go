// @title CityExpress API
// @version 1.0
// @description Production-grade grocery backend for CityExpress.
// @termsOfService https://your-company/terms
// @contact.name Dev Team
// @contact.email dev@your-company
// @license.name MIT
// @host localhost:8080
// @BasePath /api/v1
// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization

package main

import (
	"ecomm/internal/database"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	if err := database.InitDB(); err != nil {
		log.Fatalf("DB init failed: %v", err)
	}
	defer database.InitDB()
	fmt.Println("database connected successfully")

	r := gin.Default()
	api := r.Group("/api/v1")
	r.POST("/signup", HandleSignup)
	// r.GET("/api/docs/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	r.Run(":8080")

}
