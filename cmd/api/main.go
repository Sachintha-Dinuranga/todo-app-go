package main

import (
	"log"
	"todo-app-go/internal/config"
	"todo-app-go/internal/database"
	"todo-app-go/internal/handlers"
	"todo-app-go/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	// Database connection
	var cfg *config.Config
	var err error

	cfg, err = config.Load()

	if err != nil {
		log.Fatal("Failed to load configuration: ", err)
	}

	// Establish the database connection pool
	var pool *pgxpool.Pool
	pool, err = database.Connect(cfg.DatabaseURL)

	if err != nil {
		log.Fatal("Failed to connect to the database", err)
	}

	defer pool.Close()

	// define the router
	router := gin.Default()
	router.SetTrustedProxies(nil)

	// api versioning
	v1 := router.Group("/api/v1")
	v1.Use(middleware.AuthMiddleware(cfg))

	//health check
	router.GET("/health", func(c *gin.Context) {
		//map
		c.JSON(200, gin.H{
			"message":  "To do api is running.",
			"status":   "success",
			"database": "connected",
		})
	})

	// auth routes
	router.POST("/auth/register", handlers.CreateUserHandler(pool))
	router.POST("/auth/login", handlers.LoginHandler(pool, *cfg))

	// test route middleware
	router.GET("/protected", middleware.AuthMiddleware(cfg), handlers.TestProtectedHandler())

	{
		// todo routes
		v1.POST("/todos", handlers.CreateTodoHandler(pool))
		v1.GET("/todos", handlers.GetAllTodosHandler(pool))
		v1.GET("/todos/:id", handlers.GetTodoByIDHandler(pool))
		v1.PUT("/todos/:id", handlers.UpdateTodoHandler(pool))
		v1.DELETE("/todos/:id", handlers.DeleteTodoHandler(pool))

	}

	router.Run(":" + cfg.Port)
}
