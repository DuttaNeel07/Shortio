package db

import(
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	_ "github.com/joho/godotenv/autoload"
	"os"
)

func InitDB() *gorm.DB{
	
	connString := os.Getenv("POSTGRESS_CONN_STRING")

	database, err := gorm.Open(postgres.Open(connString), &gorm.Config{})

	if err != nil{
		panic(err)
	}

	return database
}