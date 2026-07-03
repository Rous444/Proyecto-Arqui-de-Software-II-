package domain

import "time"

// User representa un usuario en el sistema
type User struct {
	ID        int       `json:"id" gorm:"primaryKey;autoIncrement"`
	Email     string    `json:"email" gorm:"uniqueIndex;not null;size:255"`
	Password  string    `json:"-" gorm:"not null;size:255"` // No se expone en JSON
	Name      string    `json:"name" gorm:"not null;size:255"`
	LastName  string    `json:"last_name" gorm:"not null;size:255"`
	Role      string    `json:"role" gorm:"not null;default:'user';size:50"` // "user", "admin", "owner"
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

// CreateUserRequest representa la solicitud para crear un usuario
type CreateUserRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
	LastName string `json:"last_name"`
	AdminCode string `json:"admin_code,omitempty"`
}

// UpdateUserRequest representa la solicitud para actualizar un usuario
type UpdateUserRequest struct {
	Name     string `json:"name,omitempty"`
	LastName string `json:"last_name,omitempty"`
	Email    string `json:"email,omitempty"`
}

// LoginRequest representa la solicitud de login
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// LoginResponse representa la respuesta de login
type LoginResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

// UserRepository define la interfaz para el repositorio de usuarios
type UserRepository interface {
	Create(user *User) error
	GetByID(id int) (*User, error)
	GetByEmail(email string) (*User, error)
	Update(id int, user *User) error
	Delete(id int) error
	List() ([]*User, error)
}

// UserService define la interfaz para el servicio de usuarios
type UserService interface {
	CreateUser(req *CreateUserRequest) (*User, error)
	GetUserByID(id int) (*User, error)
	GetUserByEmail(email string) (*User, error)
	UpdateUser(id int, req *UpdateUserRequest) (*User, error)
	DeleteUser(id int) error
	ListUsers() ([]*User, error)
	Login(req *LoginRequest) (*LoginResponse, error)
	GetMe(userID int) (*User, error)
}
