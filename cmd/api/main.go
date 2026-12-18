package main

import (
	"log"
	"todo-app-go/internal/config"
	"todo-app-go/internal/database"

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

	router := gin.Default()
	router.SetTrustedProxies(nil)
	router.GET("/", func(c *gin.Context) {
		//map
		c.JSON(200, gin.H{
			"message":  "To do api is running.",
			"status":   "success",
			"database": "connected",
		})
	})

	router.Run(":", cfg.Port) // listens on 0.0.0.0:8080 by default
}
