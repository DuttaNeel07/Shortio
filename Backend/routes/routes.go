package routes

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/DuttaNeel07/Shortio/Backend/handlers"
)

func RegisterRoutes(router *gin.Engine, database *gorm.DB){

	router.GET("/hello", handlers.HandleHello())
	router.GET("/links", handlers.GetUrls(database))
	router.POST("/short", handlers.HandleRandomSlug(database ))
}