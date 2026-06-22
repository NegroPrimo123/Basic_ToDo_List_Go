CREATE TABLE IF NOT EXISTS todos (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    completed BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS users(
    id SERIAL PRIMARY KEY,
    name text,
    first_name text,
    last_name text,
    age int NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
)


-- type User struct {
-- 	ID        int       `json:"id"`
-- 	Name      string    `json:"name"`
-- 	FirstName string    `json:"first_name"`
-- 	LastName  string    `json:"last_name"`
-- 	Age       int       `json:"age"`
-- 	CreatedAt time.Time `json:"created_at"`
-- 	UpdatedAt time.Time `json:"updated_at"`
-- }


-- Индекс для быстрого поиска по статусу
CREATE INDEX idx_todos_completed ON todos(completed);