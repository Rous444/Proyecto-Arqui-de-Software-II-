package repository

import (
	"database/sql"
	"time"
	"users-api/internal/domain"
	"users-api/pkg/db"
)

type userRepository struct {
	db *sql.DB
}

// NewUserRepository crea una nueva instancia del repositorio de usuarios
func NewUserRepository() domain.UserRepository {
	return &userRepository{
		db: db.DB,
	}
}

// Create crea un nuevo usuario en la base de datos
func (r *userRepository) Create(user *domain.User) error {
	query := `
		INSERT INTO users (email, password, name, last_name, role, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`

	err := r.db.QueryRow(
		query,
		user.Email,
		user.Password,
		user.Name,
		user.LastName,
		user.Role,
		time.Now(),
		time.Now(),
	).Scan(&user.ID)

	if err != nil {
		return err
	}

	return nil
}

// GetByID obtiene un usuario por su ID
func (r *userRepository) GetByID(id int) (*domain.User, error) {
	query := `
		SELECT id, email, password, name, last_name, role, created_at, updated_at
		FROM users
		WHERE id = $1
	`

	user := &domain.User{}
	err := r.db.QueryRow(query, id).Scan(
		&user.ID,
		&user.Email,
		&user.Password,
		&user.Name,
		&user.LastName,
		&user.Role,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return user, nil
}

// GetByEmail obtiene un usuario por su email
func (r *userRepository) GetByEmail(email string) (*domain.User, error) {
	query := `
		SELECT id, email, password, name, last_name, role, created_at, updated_at
		FROM users
		WHERE email = $1
	`

	user := &domain.User{}
	err := r.db.QueryRow(query, email).Scan(
		&user.ID,
		&user.Email,
		&user.Password,
		&user.Name,
		&user.LastName,
		&user.Role,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return user, nil
}

// Update actualiza un usuario existente
func (r *userRepository) Update(id int, user *domain.User) error {
	query := `
		UPDATE users
		SET email = $1, name = $2, last_name = $3, role = $4, updated_at = $5
		WHERE id = $6
	`

	result, err := r.db.Exec(query, user.Email, user.Name, user.LastName, user.Role, time.Now(), id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

// Delete elimina un usuario por su ID
func (r *userRepository) Delete(id int) error {
	query := `DELETE FROM users WHERE id = $1`

	result, err := r.db.Exec(query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

// List obtiene todos los usuarios
func (r *userRepository) List() ([]*domain.User, error) {
	query := `
		SELECT id, email, password, name, last_name, role, created_at, updated_at
		FROM users
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []*domain.User{}
	for rows.Next() {
		user := &domain.User{}
		err := rows.Scan(
			&user.ID,
			&user.Email,
			&user.Password,
			&user.Name,
			&user.LastName,
			&user.Role,
			&user.CreatedAt,
			&user.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}
