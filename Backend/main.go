package main

import (
	"log"

	"github.com/DuttaNeel07/Shortio/Backend/db"
	"github.com/DuttaNeel07/Shortio/Backend/routes"

	"github.com/gin-gonic/gin"
)


func main(){
	database := db.InitDB()

	router := gin.Default()

	routes.RegisterRoutes(router, database)
	
	log.Println("Server running on port :8080")

	if err:= router.Run(":8080"); err != nil{
		log.Fatal(err)
	}
}
