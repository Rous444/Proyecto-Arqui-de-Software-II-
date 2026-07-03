package controllers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"users-api/internal/domain"
	"users-api/internal/service"
	"users-api/pkg/middleware"

	"github.com/gorilla/mux"
)

type UserController struct {
	service domain.UserService
}

// NewUserController crea una nueva instancia del controlador de usuarios
func NewUserController() *UserController {
	return &UserController{
		service: service.NewUserService(),
	}
}

// CreateUser maneja la creación de un nuevo usuario
// POST /api/users
func (c *UserController) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req domain.CreateUserRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Formato de solicitud inválido")
		return
	}

	user, err := c.service.CreateUser(&req)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondWithJSON(w, http.StatusCreated, user)
}

// GetUser maneja la obtención de un usuario por ID
// GET /api/users/{id}
func (c *UserController) GetUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "ID de usuario inválido")
		return
	}

	user, err := c.service.GetUserByID(id)
	if err != nil {
		respondWithError(w, http.StatusNotFound, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, user)
}

// UpdateUser maneja la actualización de un usuario
// PUT /api/users/{id}
func (c *UserController) UpdateUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "ID de usuario inválido")
		return
	}

	var req domain.UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Formato de solicitud inválido")
		return
	}

	user, err := c.service.UpdateUser(id, &req)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, user)
}

// DeleteUser maneja la eliminación de un usuario
// DELETE /api/users/{id}
func (c *UserController) DeleteUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "ID de usuario inválido")
		return
	}

	err = c.service.DeleteUser(id)
	if err != nil {
		respondWithError(w, http.StatusNotFound, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]string{"message": "Usuario eliminado exitosamente"})
}

// ListUsers maneja la obtención de todos los usuarios
// GET /api/users
func (c *UserController) ListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := c.service.ListUsers()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, users)
}

// Login maneja la autenticación de usuarios
// POST /api/users/login
func (c *UserController) Login(w http.ResponseWriter, r *http.Request) {
	var req domain.LoginRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Formato de solicitud inválido")
		return
	}

	response, err := c.service.Login(&req)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, response)
}

// GetMe maneja la obtención del usuario actual autenticado
// GET /api/users/me
func (c *UserController) GetMe(w http.ResponseWriter, r *http.Request) {
	// Obtener userID del contexto (establecido por AuthMiddleware)
	user, ok := r.Context().Value(middleware.UserContextKey).(*domain.User)
	if !ok || user == nil {
		respondWithError(w, http.StatusUnauthorized, "Usuario no autenticado")
		return
	}

	me, err := c.service.GetMe(user.ID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, me)
}

// ValidateUser endpoint simple para validar si un usuario existe (para uso entre microservicios)
// GET /api/users/{id}/validate
func (c *UserController) ValidateUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "ID de usuario inválido")
		return
	}

	user, err := c.service.GetUserByID(id)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Usuario no encontrado")
		return
	}

	// Solo devolver confirmación de existencia con datos mínimos
	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"exists": true,
		"id":     user.ID,
		"name":   user.Name + " " + user.LastName,
		"email":  user.Email,
	})
}

// Helper functions

// respondWithError envía una respuesta de error en formato JSON
func respondWithError(w http.ResponseWriter, code int, message string) {
	respondWithJSON(w, code, map[string]string{"error": message})
}

// respondWithJSON envía una respuesta en formato JSON
func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, err := json.Marshal(payload)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(err.Error()))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}
