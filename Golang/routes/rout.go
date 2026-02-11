package routes

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"task-management-service/controllers"
	"task-management-service/middleware"

	"go.elastic.co/apm/module/apmgin"
)

func SetupRouter() *gin.Engine {

	router := gin.New()
	router.Use(gin.Recovery())

	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "OPTIONS", "PUT", "PATCH", "DELETE"},
		AllowHeaders:     []string{"*"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: false,
		MaxAge:           86400,
	}))

	router.Use(middleware.LoggingMiddleware())
	router.Use(middleware.RateLimiter())
	router.Use(apmgin.Middleware(router))

	router.GET("/health-check", controllers.HealthCheck)
	router.POST("/user/login", controllers.UserLogin)

	// ---------- Authenticated ----------
	auth := router.Group("/", middleware.Timeout(3), middleware.AuthMiddleware())
	{

		// task routes (normal users allowed)
		auth.GET("/task/list", controllers.TaskList)
	}

	// ---------- Admin Only ----------
	admin := router.Group("/", middleware.Timeout(3), middleware.AuthMiddleware(), middleware.AdminOnlyMiddleware())
	{
		admin.POST("/task/create", controllers.CreateTask)
		auth.POST("/user/create", controllers.UserRegister)

	}

	return router
}
