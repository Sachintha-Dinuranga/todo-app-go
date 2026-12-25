package handlers

import (
	"net/http"
	"strconv"
	"todo-app-go/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Define todo struct receive from the user request
type CreateTodoInput struct {
	Title     string `json:"title" binding:"required"`
	Completed bool   `json:"completed"`
}

// struct for updated todo
type UpdateTodoInput struct {
	Title *string `json:"title"`
	// &true --> set completed as -> true
	// &false --> set completed as -> false
	// nil --> set completed as -> not provided --> dafault to false so we don't update completed column
	Completed *bool `json:"completed"`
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
			return
		}

		// send the todo data with http status to the client
		c.JSON(http.StatusCreated, todo)

	}
}

// Get all todos (closure function)
func GetAllTodosHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		todos, err := repository.GetAllTodos(pool)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, todos)

	}
}

// Get a todo by it's ID - return a closure function
func GetTodoByIDHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		idstr := c.Param("id")

		// convert string id to int id
		id, err := strconv.Atoi(idstr)

		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid todo ID"})
			return
		}

		// call the repository getbyid method with int id and save it to todo
		todo, err := repository.GetTodoByID(pool, id)

		if err != nil {
			if err == pgx.ErrNoRows {
				c.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"})
				return
			}

			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, todo)
	}
}

// update a todo by it's ID
func UpdateTodoHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		// select a specific todo
		idstr := c.Param("id")

		id, err := strconv.Atoi(idstr)

		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid todo ID"})
			return
		}

		// store todo
		var input UpdateTodoInput

		// parse the data
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if input.Title == nil && input.Completed == nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "At lease one field must be provided"})
			return
		}

		existing, err := repository.GetTodoByID(pool, id)

		// Handling todo not found and generic erros
		if err != nil {
			if err == pgx.ErrNoRows {
				c.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"})
				return
			}

			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		title := existing.Title

		if input.Title != nil {
			title = *input.Title
		}

		// handling response
		completed := existing.Completed

		if input.Completed != nil {
			completed = *input.Completed
		}

		// call the repository method
		todo, err := repository.UpdateTodoByID(pool, id, title, completed)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// if everything ok send status ok with the todo to the FE
		c.JSON(http.StatusOK, todo)

	}
}

// Delete a todo by it's ID
func DeleteTodoHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		idstr := c.Param("id")

		// convert string id to int id
		id, err := strconv.Atoi(idstr)

		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid todo ID"})
			return

		}

		err = repository.DeleteTodoByID(pool, id)

		if err != nil {
			if err.Error() == "todo with id "+idstr+"not found" {
				c.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Todo deleted successfully"})
	}
}
