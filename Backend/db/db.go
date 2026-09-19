package db

import(
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	_ "github.com/joho/godotenv/autoload"
	"github.com/DuttaNeel07/Shortio/Backend/models"
	"log"
	"os"
)

func InitDB() *gorm.DB{
	
	connString := os.Getenv("POSTGRESS_CONN_STRING")

	database, err := gorm.Open(postgres.Open(connString), &gorm.Config{})

	if err != nil{
		panic(err)
	}

	
    err = database.AutoMigrate(&models.URL{})
    if err != nil {
        log.Fatal("Failed to migrate database:", err)
    }

	var dbName, user, schema, host string

err = database.Raw(`
    SELECT
        current_database(),
        current_user,
        current_schema(),
        COALESCE(inet_server_addr()::text, 'NULL')
`).Row().Scan(&dbName, &user, &schema, &host)

if err != nil {
    log.Fatal("Failed to get database information:", err)
}

log.Println("DB:", dbName)
log.Println("USER:", user)
log.Println("SCHEMA:", schema)
log.Println("HOST:", host)

	return database
}