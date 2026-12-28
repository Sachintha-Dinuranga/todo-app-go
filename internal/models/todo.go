package models

import "time"

type Todo struct {
	ID        int       `json:"id" db:"id"` // request json id should map to database id column
	Title     string    `json:"title" db:"title"`
	Completed bool      `json:"completed" db:"completed"`
	Createdat time.Time `json:"created_at" db:"created_at"`
	Updatedat time.Time `json:"updated_at" db:"updated_at"`
	UserID    string    `json:"user_id" db:"user_id"`
}
