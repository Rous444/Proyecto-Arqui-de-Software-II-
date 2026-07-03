package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

type contextKey string

const userContextKey contextKey = "auth_user"

// AuthUser representa los datos mínimos del usuario autenticado
type AuthUser struct {
	ID    int
	Email string
	Role  string
}

// AuthMiddleware valida el token JWT y agrega el usuario al contexto
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			respondWithError(w, http.StatusUnauthorized, "Token de autorización requerido")
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			respondWithError(w, http.StatusUnauthorized, "Formato de token inválido. Use: Bearer <token>")
			return
		}

		tokenString := parts[1]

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

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			respondWithError(w, http.StatusUnauthorized, "Token inválido")
			return
		}

		id, ok := claims["id"].(float64)
		if !ok {
			respondWithError(w, http.StatusUnauthorized, "Token inválido: ID no encontrado")
			return
		}

		email, _ := claims["email"].(string)
		role, _ := claims["role"].(string)

		authUser := &AuthUser{
			ID:    int(id),
			Email: email,
			Role:  role,
		}

		ctx := context.WithValue(r.Context(), userContextKey, authUser)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// AdminOnlyMiddleware garantiza que solo un admin pueda pasar
func AdminOnlyMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, ok := GetAuthUser(r.Context())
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

// GetAuthUser obtiene el usuario autenticado desde el contexto
func GetAuthUser(ctx context.Context) (*AuthUser, bool) {
	user, ok := ctx.Value(userContextKey).(*AuthUser)
	return user, ok
}

func respondWithError(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}
