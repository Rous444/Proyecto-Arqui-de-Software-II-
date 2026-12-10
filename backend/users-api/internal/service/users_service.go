package service

import (
	"errors"
	"os"
	"time"
	"users-api/internal/domain"
	"users-api/internal/repository"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type userService struct {
	repo domain.UserRepository
}

// NewUserService crea una nueva instancia del servicio de usuarios
func NewUserService() domain.UserService {
	return NewUserServiceWithRepository(repository.NewUserRepository())
}

// NewUserServiceWithRepository recibe el repositorio desde afuera (inyección de
// dependencias). Así los tests pueden pasarle un repositorio en memoria.
func NewUserServiceWithRepository(repo domain.UserRepository) domain.UserService {
	return &userService{repo: repo}
}

// hashPassword encripta la contraseña usando bcrypt
func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// checkPassword verifica si la contraseña coincide con el hash
func checkPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// generateToken genera un token JWT para el usuario
func generateToken(user *domain.User) (string, error) {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "your-jwt-secret-key"
	}

	claims := jwt.MapClaims{
		"id":    user.ID,
		"email": user.Email,
		"role":  user.Role,
		"exp":   time.Now().Add(time.Hour).Unix(), //expira en 1hora
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// CreateUser crea un nuevo usuario
func (s *userService) CreateUser(req *domain.CreateUserRequest) (*domain.User, error) {
	// Validar que el email no esté vacío
	if req.Email == "" {
		return nil, errors.New("el email es requerido")
	}

	// Validar que la contraseña tenga al menos 6 caracteres
	if len(req.Password) < 6 {
		return nil, errors.New("la contraseña debe tener al menos 6 caracteres")
	}

	// Validar que el email no exista
	existingUser, err := s.repo.GetByEmail(req.Email)
	if err != nil {
		return nil, err
	}
	if existingUser != nil {
		return nil, errors.New("el email ya está registrado")
	}

	// Hashear la contraseña
	hashedPassword, err := hashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	// Asignar rol: por defecto user; si el admin code coincide, se asigna admin
	role := "user"
	inviteCode := os.Getenv("ADMIN_INVITE_CODE")
	if inviteCode != "" && req.AdminCode == inviteCode {
		role = "admin"
	}

	user := &domain.User{
		Email:    req.Email,
		Password: hashedPassword,
		Name:     req.Name,
		LastName: req.LastName,
		Role:     role,
	}

	err = s.repo.Create(user)
	if err != nil {
		return nil, err
	}

	// No exponer la contraseña en la respuesta
	user.Password = ""

	return user, nil
}

// GetUserByID obtiene un usuario por su ID
func (s *userService) GetUserByID(id int) (*domain.User, error) {
	user, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, errors.New("usuario no encontrado")
	}

	// No exponer la contraseña
	user.Password = ""

	return user, nil
}

// GetUserByEmail obtiene un usuario por su email
func (s *userService) GetUserByEmail(email string) (*domain.User, error) {
	user, err := s.repo.GetByEmail(email)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, errors.New("usuario no encontrado")
	}

	// No exponer la contraseña
	user.Password = ""

	return user, nil
}

// UpdateUser actualiza un usuario existente
func (s *userService) UpdateUser(id int, req *domain.UpdateUserRequest) (*domain.User, error) {
	// Obtener el usuario existente
	user, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, errors.New("usuario no encontrado")
	}

	// Actualizar solo los campos proporcionados
	if req.Name != "" {
		user.Name = req.Name
	}
	if req.LastName != "" {
		user.LastName = req.LastName
	}
	if req.Email != "" {
		// Verificar que el nuevo email no esté en uso
		existingUser, err := s.repo.GetByEmail(req.Email)
		if err != nil {
			return nil, err
		}
		if existingUser != nil && existingUser.ID != id {
			return nil, errors.New("el email ya está en uso por otro usuario")
		}
		user.Email = req.Email
	}

	err = s.repo.Update(id, user)
	if err != nil {
		return nil, err
	}

	// Obtener el usuario actualizado
	updatedUser, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// No exponer la contraseña
	updatedUser.Password = ""

	return updatedUser, nil
}

// DeleteUser elimina un usuario
func (s *userService) DeleteUser(id int) error {
	// Verificar que el usuario existe
	user, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	if user == nil {
		return errors.New("usuario no encontrado")
	}

	return s.repo.Delete(id)
}

// ListUsers obtiene todos los usuarios
func (s *userService) ListUsers() ([]*domain.User, error) {
	users, err := s.repo.List()
	if err != nil {
		return nil, err
	}

	// No exponer las contraseñas
	for _, user := range users {
		user.Password = ""
	}

	return users, nil
}

// Login autentica un usuario y retorna un token JWT
func (s *userService) Login(req *domain.LoginRequest) (*domain.LoginResponse, error) {
	// Validar que el email y contraseña no estén vacíos
	if req.Email == "" || req.Password == "" {
		return nil, errors.New("email y contraseña son requeridos")
	}

	// Obtener el usuario por email
	user, err := s.repo.GetByEmail(req.Email)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, errors.New("credenciales inválidas")
	}

	// Verificar la contraseña
	if !checkPassword(req.Password, user.Password) {
		return nil, errors.New("credenciales inválidas")
	}

	// Generar token JWT
	token, err := generateToken(user)
	if err != nil {
		return nil, err
	}

	// No exponer la contraseña
	user.Password = ""

	return &domain.LoginResponse{
		Token: token,
		User:  *user,
	}, nil
}

// GetMe obtiene el usuario actual basado en el ID del token
func (s *userService) GetMe(userID int) (*domain.User, error) {
	return s.GetUserByID(userID)
}
