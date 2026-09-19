package handlers

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/DuttaNeel07/Shortio/Backend/models"
	"github.com/DuttaNeel07/Shortio/Backend/services"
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
		var urls []models.URL
		result := database.Find(&urls)

		if result.Error != nil{
			log.Println("Error listing links")
			log.Fatal("Exit")
		}

		c.JSON(http.StatusOK, urls)
		
	}
} 

func HandleRandomSlug(database *gorm.DB) gin.HandlerFunc{
	return func (c *gin.Context){
		url := c.Query("url")
		var link models.URL
		short := services.CreateHash(url)
		link.OriginalUrl = url;
		link.ShortCode = short
		link.CustomCode= ""

		result := database.Create(&link)

		if result.Error != nil{
			log.Fatal("Unable to create link", result.Error)
		}

		c.JSON(http.StatusAccepted, short)
	}
}