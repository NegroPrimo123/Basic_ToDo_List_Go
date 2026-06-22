package repository

import (
	"database/sql"
	"fmt"
	"todo-app/internal/domain"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) CreateUser(user *domain.User) error {
	query := `
		INSERT INTO users (name, first_name, last_name, age) 
		VALUES ($1, $2, $3, $4)
		returning id, name, first_name, last_name, age, created_at, updated_at
		`

	err := r.db.QueryRow(
		query,
		user.Name,
		user.FirstName,
		user.LastName,
		user.Age,
	).Scan(&user.ID, &user.Name, &user.FirstName, &user.LastName, &user.Age, &user.CreatedAt, &user.UpdatedAt)

	return err
}

func (r *UserRepository) GetAllUsers() ([]domain.User, error) {
	query :=
		`
	SELECT id, name, first_name, last_name, age, created_at, updated_at 
	FROM users 
	ORDER BY id DESC
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []domain.User

	for rows.Next() {
		var u domain.User
		err := rows.Scan(&u.ID, &u.Name, &u.FirstName, &u.LastName, &u.Age, &u.CreatedAt, &u.UpdatedAt)

		if err != nil {
			return nil, err
		}
		result = append(result, u)
	}
	return result, nil
}

func (r *UserRepository) GetUserById(id int) (*domain.User, error) {
	query := `
	SELECT id, name, first_name, last_name, age, created_at, updated_at 
	FROM users 
	Where id = $1
	`

	var result domain.User

	err := r.db.QueryRow(query, id).Scan(
		&result.ID,
		&result.Name,
		&result.FirstName,
		&result.LastName,
		&result.Age,
		&result.CreatedAt,
		&result.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &result, nil
}

func (r *UserRepository) UpdateUser(id int, user *domain.User) error {
	query := `
	UPDATE users
	SET name = $1, first_name = $2, last_name = $3, age = $4, updated_at = CURRENT_TIMESTAMP
	Where id = $5
	RETURNING updated_at
	`
	err := r.db.QueryRow(
		query,
		user.Name,
		user.FirstName,
		user.LastName,
		user.Age,
		id,
	).Scan(&user.UpdatedAt)

	return err
}

func (r *UserRepository) DeleteUser(id int) error {
	query := `
	DELETE 
	from users
	where id = $1
	`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return err
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("user with id %d not found", id)
	}
	return nil
}
