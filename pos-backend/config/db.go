package config

import (
	"fmt"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"pos-backend/models"
)

var DB *gorm.DB

func ConnectDatabase() {
	host := "localhost"
	user := "postgres"
	password := "ayesha123" 
	dbName := "pos_database"
	port := "5432"

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		host, user, password, dbName, port,
	)

	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		log.Fatal("❌ Failed to connect to database: ", err)
		os.Exit(1)
	}

	fmt.Println("✅ Database Connected Successfully!")

	// Auto migrate models
	DB.AutoMigrate(
		&models.User{},
		&models.Customer{},
		&models.Item{},
		&models.Order{},
		&models.OrderItem{},
	)

	fmt.Println("✅ Tables Migrated Successfully!")
}
