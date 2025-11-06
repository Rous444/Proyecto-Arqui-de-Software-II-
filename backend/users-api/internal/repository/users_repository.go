package repository

import (
	"errors"
	"users-api/internal/domain"
	"users-api/pkg/db"

	"gorm.io/gorm"
)

type userRepository struct {
	db *gorm.DB
}

// NewUserRepository crea una nueva instancia del repositorio de usuarios
func NewUserRepository() domain.UserRepository {
	return &userRepository{
		db: db.DB,
	}
}

// Create crea un nuevo usuario en la base de datos usando GORM
func (r *userRepository) Create(user *domain.User) error {
	result := r.db.Create(user)
	if result.Error != nil {
		return result.Error
	}
	return nil
}

// GetByID obtiene un usuario por su ID usando GORM
func (r *userRepository) GetByID(id int) (*domain.User, error) {
	user := &domain.User{}
	result := r.db.First(user, id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, result.Error
	}
	return user, nil
}

// GetByEmail obtiene un usuario por su email usando GORM
func (r *userRepository) GetByEmail(email string) (*domain.User, error) {
	user := &domain.User{}
	result := r.db.Where("email = ?", email).First(user)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, result.Error
	}
	return user, nil
}

// Update actualiza un usuario existente usando GORM
func (r *userRepository) Update(id int, user *domain.User) error {
	result := r.db.Model(&domain.User{}).Where("id = ?", id).Updates(user)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// Delete elimina un usuario por su ID usando GORM
func (r *userRepository) Delete(id int) error {
	result := r.db.Delete(&domain.User{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// List obtiene todos los usuarios usando GORM
func (r *userRepository) List() ([]*domain.User, error) {
	users := []*domain.User{}
	result := r.db.Order("created_at DESC").Find(&users)
	if result.Error != nil {
		return nil, result.Error
	}
	return users, nil
}
