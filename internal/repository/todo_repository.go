package repository

import (
	"database/sql"
	"fmt"
	"todo-app/internal/domain"
)

type TodoRepository struct {
	db *sql.DB
}

func NewTodoRepository(db *sql.DB) *TodoRepository {
	return &TodoRepository{db: db}
}

func (r *TodoRepository) Create(todo *domain.Todo) error {
	query := `
        INSERT INTO todos (title, description, completed)
        VALUES ($1, $2, $3)
        RETURNING id, created_at, updated_at
    `
	err := r.db.QueryRow(
		query,
		todo.Title,
		todo.Description,
		todo.Completed,
	).Scan(&todo.ID, &todo.CreatedAt, &todo.UpdatedAt)

	return err
}

func (r *TodoRepository) GetAll() ([]domain.Todo, error) {
	query := `SELECT id, title, description, completed, created_at, updated_at FROM todos ORDER BY id DESC`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var todos []domain.Todo
	for rows.Next() {
		var t domain.Todo
		err := rows.Scan(&t.ID, &t.Title, &t.Description, &t.Completed, &t.CreatedAt, &t.UpdatedAt)
		if err != nil {
			return nil, err
		}
		todos = append(todos, t)
	}
	return todos, nil
}

func (r *TodoRepository) GetByID(id int) (*domain.Todo, error) {
	query := `SELECT id, title, description, completed, created_at, updated_at FROM todos WHERE id = $1`
	var t domain.Todo
	err := r.db.QueryRow(query, id).Scan(
		&t.ID, &t.Title, &t.Description, &t.Completed, &t.CreatedAt, &t.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *TodoRepository) Update(id int, todo *domain.Todo) error {
	query := `
        UPDATE todos 
        SET title = $1, description = $2, completed = $3, updated_at = CURRENT_TIMESTAMP
        WHERE id = $4
        RETURNING updated_at
    `
	err := r.db.QueryRow(query, todo.Title, todo.Description, todo.Completed, id).Scan(&todo.UpdatedAt)
	return err
}

func (r *TodoRepository) Delete(id int) error {
	query := `DELETE FROM todos WHERE id = $1`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return err
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("todo with id %d not found", id)
	}
	return nil
}

func (r *TodoRepository) ToggleComplete(id int) error {
	query := `
        UPDATE todos 
        SET completed = NOT completed, updated_at = CURRENT_TIMESTAMP
        WHERE id = $1
    `
	result, err := r.db.Exec(query, id)
	if err != nil {
		return err
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("todo with id %d not found", id)
	}
	return nil
}