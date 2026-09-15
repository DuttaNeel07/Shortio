package handlers

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/DuttaNeel07/Shortio/Backend/model"
)


func HandleHello() gin.HandlerFunc{

	return func(c *gin.Context){
		c.JSON(http.StatusOK, gin.H{
			"message" : "Hello User",
		})
	}

}

func GetUrls(database *gorm.DB) gin.HandlerFunc{
	return func(c *gin.Context){
		var urls []model.URL
		result := database.Find(&urls)

		if result.Error != nil{
			log.Println("Error listing links")
			log.Fatal("Exit")
		}

		c.JSON(http.StatusOK, urls)
		
	}
} 