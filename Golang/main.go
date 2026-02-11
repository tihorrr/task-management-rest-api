package main

import (
	"log"
	"os"
	"task-management-service/database"
	"task-management-service/routes"

	"task-management-service/utils"

	"github.com/sirupsen/logrus"

	"time"

	"github.com/go-co-op/gocron"
	"github.com/joho/godotenv"
)

func init() {

	if err := godotenv.Load(); err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}

	// Initialize the logger from the config package
	utils.InitializeLogger()
}

func main() {

	// Initialize the database
	database.TnittaskManagementServiceDB()
	// Defer a function to close the "prime" database connection
	defer func() {
		if db, err := database.TaskManagementServiceDB.DB(); err == nil {
			logrus.Error("db not init")
			db.Close()
		}
	}()

	// Initialize Redis
	// redisClient := database.InitRedis()
	// defer database.CloseRedis()

	// Check if Redis initialized successfully
	// if redisClient == nil {
	// 	logrus.Fatal("Failed to initialize Redis. Exiting application.")
	// }

	// Create a new Gin router
	router := routes.SetupRouter()

	// Create a new gocron scheduler
	scheduler := gocron.NewScheduler(time.UTC)

	// Start the gocron scheduler in the background
	scheduler.StartAsync()

	router.Static("/assets", "./assets")
	router.Run(":" + os.Getenv("APP_PORT"))

	scheduler.Stop()

	// Start the server
	router.Run(":" + os.Getenv("APP_PORT"))
}
