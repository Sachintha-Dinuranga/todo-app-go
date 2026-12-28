package repository

import (
	"context"
	"fmt"
	"time"
	"todo-app-go/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Create todo
func CreatedTodo(pool *pgxpool.Pool, title string, completed bool, user_id string) (*models.Todo, error) {
	var ctx context.Context
	var cancel context.CancelFunc
	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var query string = `
		INSERT INTO todos (title, completed, user_id)
		VALUES ($1, $2, $3)
		RETURNING id, title, completed, created_at, updated_at, user_id
	
	`
	var todo models.Todo

	var err error = pool.QueryRow(ctx, query, title, completed, user_id).Scan(
		&todo.ID,
		&todo.Title,
		&todo.Completed,
		&todo.Createdat,
		&todo.Updatedat,
		&todo.Updatedat,
		&todo.UserID,
	)

	if err != nil {
		return nil, err
	}

	return &todo, nil
}

// Get all todo
func GetAllTodos(pool *pgxpool.Pool, user_id string) ([]models.Todo, error) {
	var ctx context.Context
	var cancel context.CancelFunc

	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// query string to get all todos
	var query string = `
		SELECT id, title, completed, created_at, updated_at, user_id
		FROM todos
		WHERE user_id = $1
		ORDER BY created_at DESC
	
	`
	// execute the query
	var rows, err = pool.Query(ctx, query, user_id)

	// if any errors occurs return empty value with error
	if err != nil {
		return nil, err
	}

	defer rows.Close() // release database resources

	//create empty slice to store todos
	var todos []models.Todo = []models.Todo{}

	//iterate through each of the rows, each iteration send a one value
	for rows.Next() {
		var todo models.Todo

		err = rows.Scan(
			&todo.ID,
			&todo.Title,
			&todo.Completed,
			&todo.Createdat,
			&todo.Updatedat,
			&todo.UserID,
		)

		if err != nil {
			return nil, err
		}

		// append all new todo's to todos slice
		todos = append(todos, todo)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	// if all things are success return todos list
	return todos, nil

}

// Get one todo using todo ID
func GetTodoByID(pool *pgxpool.Pool, id int, user_id string) (*models.Todo, error) {
	var ctx context.Context
	var cancel context.CancelFunc

	// timeout request context after 5 seconds - if it doesn't work after 5 seconds it does not going to work
	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// query
	var query string = `
		SELECT id, title, completed, created_at, updated_at, user_id
		FROM todos
		WHERE id = $1 AND user_id = $2
	
	`

	// store the todo in a variable
	var todo models.Todo

	// execute sql query
	var err error = pool.QueryRow(ctx, query, id, user_id).Scan(
		&todo.ID,
		&todo.Title,
		&todo.Completed,
		&todo.Createdat,
		&todo.Updatedat,
		&todo.UserID,
	)

	if err != nil {
		return nil, err
	}

	return &todo, nil
}

// Update a todo using todo ID
func UpdateTodoByID(pool *pgxpool.Pool, id int, title string, completed bool, user_id string) (*models.Todo, error) {
	var ctx context.Context
	var cancel context.CancelFunc

	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var query string = `
		UPDATE todos
		SET title = $1, completed = $2, updated_at = CURRENT_TIMESTAMP
		WHERE id = $3 AND user_id = $4
		RETURNING id, title, completed, created_at, updated_at, user_id
	
	`

	var todo models.Todo

	var err error = pool.QueryRow(ctx, query, title, completed, id, user_id).Scan(
		&todo.ID,
		&todo.Title,
		&todo.Completed,
		&todo.Createdat,
		&todo.Updatedat,
		&todo.UserID,
	)

	if err != nil {
		return nil, err
	}

	return &todo, nil

}

// Delete a todo using ID -> only return a error
func DeleteTodoByID(pool *pgxpool.Pool, id int, user_id string) error {
	var ctx context.Context
	var cancel context.CancelFunc

	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var query string = `
		DELETE FROM todos
		WHERE id = $1 AND user_id = $2
	`

	// commandTag contain information about delete operation
	var commandTag, err = pool.Exec(ctx, query, id, user_id)

	if err != nil {
		return err
	}

	if commandTag.RowsAffected() == 0 {
		return fmt.Errorf("todo with id %d not found", id)
	}

	return nil
}
