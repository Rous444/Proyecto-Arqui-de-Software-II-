package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"strings"
	"users-api/internal/domain"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/mux"
)

type contextKey string

const UserContextKey contextKey = "user"

// AuthMiddleware valida el token JWT y agrega la información del usuario al contexto
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			respondWithError(w, http.StatusUnauthorized, "Token de autorización requerido")
			return
		}

		// Extraer el token del header "Bearer <token>"
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			respondWithError(w, http.StatusUnauthorized, "Formato de token inválido. Use: Bearer <token>")
			return
		}

		tokenString := parts[1]

		// Validar y parsear el token
		secret := os.Getenv("JWT_SECRET")
		if secret == "" {
			secret = "your-jwt-secret-key"
		}

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(secret), nil
		}, jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())

		if err != nil || !token.Valid {
			respondWithError(w, http.StatusUnauthorized, "Token inválido o expirado")
			return
		}

		// Extraer claims
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			respondWithError(w, http.StatusUnauthorized, "Token inválido")
			return
		}

		// Crear objeto User con la información del token
		userID, ok := claims["id"].(float64)
		if !ok {
			respondWithError(w, http.StatusUnauthorized, "Token inválido: ID no encontrado")
			return
		}

		email, _ := claims["email"].(string)
		role, _ := claims["role"].(string)

		user := &domain.User{
			ID:    int(userID),
			Email: email,
			Role:  role,
		}

		// Agregar usuario al contexto
		ctx := context.WithValue(r.Context(), UserContextKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// AdminOnlyMiddleware verifica que el usuario sea admin
func AdminOnlyMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, ok := r.Context().Value(UserContextKey).(*domain.User)
		if !ok || user == nil {
			respondWithError(w, http.StatusUnauthorized, "Usuario no autenticado")
			return
		}

		if user.Role != "admin" {
			respondWithError(w, http.StatusForbidden, "Acceso denegado. Se requieren permisos de administrador")
			return
		}

		next.ServeHTTP(w, r)
	})
}

// AdminOrOwnerMiddleware verifica que el usuario sea admin o el dueño del recurso
func AdminOrOwnerMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, ok := r.Context().Value(UserContextKey).(*domain.User)
		if !ok || user == nil {
			respondWithError(w, http.StatusUnauthorized, "Usuario no autenticado")
			return
		}

		// Si es admin, permitir acceso
		if user.Role == "admin" {
			next.ServeHTTP(w, r)
			return
		}

		// Si no es admin, verificar que sea el dueño del recurso
		vars := mux.Vars(r)
		resourceID, ok := vars["id"]
		if !ok || resourceID == "" {
			respondWithError(w, http.StatusBadRequest, "ID de recurso no encontrado")
			return
		}

		// Convertir resourceID a int para comparar
		id, err := strconv.Atoi(resourceID)
		if err != nil {
			respondWithError(w, http.StatusBadRequest, "ID de recurso inválido")
			return
		}

		// Si no es admin, solo puede operar sobre su propio usuario.
		// (Antes cualquier usuario con role "owner" podía editar/borrar a otros.)
		if user.ID == id {
			next.ServeHTTP(w, r)
			return
		}

		respondWithError(w, http.StatusForbidden, "Acceso denegado. Solo el administrador o el dueño del recurso pueden realizar esta operación")
	})
}

// GetUserFromContext obtiene el usuario del contexto
func GetUserFromContext(ctx context.Context) (*domain.User, bool) {
	user, ok := ctx.Value(UserContextKey).(*domain.User)
	return user, ok
}

func respondWithError(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}

