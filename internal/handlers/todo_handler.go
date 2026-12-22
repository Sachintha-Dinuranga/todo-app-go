package handlers

import (
	"net/http"
	"todo-app-go/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Define todo struct receive from the user request
type CreateTodoInput struct {
	Title     string `json:"title" binding:"required"`
	Completed bool   `json:"completed"`
}

// Create the handler to handle the request - return closure
func CreateTodoHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input CreateTodoInput

		// parsing incoming request
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// talk to the repository
		todo, err := repository.CreatedTodo(pool, input.Title, input.Completed)

		// check whether if there is any error in above operation
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}

		// send the todo data with http status to the client
		c.JSON(http.StatusCreated, todo)

	}
}

// Get all todos
func GetTodoHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {

	}
}
