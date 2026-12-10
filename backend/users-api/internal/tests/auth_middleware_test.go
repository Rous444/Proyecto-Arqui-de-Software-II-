package tests

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"users-api/pkg/middleware"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/mux"
)

const testSecret = "secreto-de-test"

func tokenPara(t *testing.T, secret string, id int, role string, exp time.Time) string {
	t.Helper()
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id":    id,
		"email": "test@test.com",
		"role":  role,
		"exp":   exp.Unix(),
	}).SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("error firmando token: %v", err)
	}
	return "Bearer " + token
}

var ok200 = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })

// requestA simula PUT /api/users/{id} con el token dado.
func requestA(handler http.Handler, targetID, authHeader string) int {
	req := httptest.NewRequest(http.MethodPut, "/api/users/"+targetID, nil)
	req = mux.SetURLVars(req, map[string]string{"id": targetID})
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec.Code
}

// Autenticación: token ausente, vencido o firmado con otro secreto → 401.
func TestUsersAuthMiddleware_Autenticacion(t *testing.T) {
	t.Setenv("JWT_SECRET", testSecret)
	handler := middleware.AuthMiddleware(ok200)
	enUnaHora := time.Now().Add(time.Hour)

	if code := requestA(handler, "1", ""); code != http.StatusUnauthorized {
		t.Errorf("sin token: esperaba 401, obtuvo %d", code)
	}
	if code := requestA(handler, "1", tokenPara(t, testSecret, 1, "user", time.Now().Add(-time.Minute))); code != http.StatusUnauthorized {
		t.Errorf("token vencido: esperaba 401, obtuvo %d", code)
	}
	if code := requestA(handler, "1", tokenPara(t, "otro-secreto", 1, "admin", enUnaHora)); code != http.StatusUnauthorized {
		t.Errorf("firma inválida: esperaba 401, obtuvo %d", code)
	}
	if code := requestA(handler, "1", tokenPara(t, testSecret, 1, "user", enUnaHora)); code != http.StatusOK {
		t.Errorf("token válido: esperaba 200, obtuvo %d", code)
	}
}

// Autorización: PUT/DELETE /users/{id} solo para el admin o el propio usuario.
func TestAdminOrOwnerMiddleware_Autorizacion(t *testing.T) {
	t.Setenv("JWT_SECRET", testSecret)
	handler := middleware.AuthMiddleware(middleware.AdminOrOwnerMiddleware(ok200))
	exp := time.Now().Add(time.Hour)

	casos := []struct {
		nombre   string
		target   string
		token    string
		esperado int
	}{
		{"usuario edita su propio perfil", "5", tokenPara(t, testSecret, 5, "user", exp), http.StatusOK},
		{"usuario edita a otro", "7", tokenPara(t, testSecret, 5, "user", exp), http.StatusForbidden},
		{"owner de canchas edita a otro usuario", "7", tokenPara(t, testSecret, 5, "owner", exp), http.StatusForbidden},
		{"admin edita a cualquiera", "7", tokenPara(t, testSecret, 1, "admin", exp), http.StatusOK},
	}

	for _, c := range casos {
		if code := requestA(handler, c.target, c.token); code != c.esperado {
			t.Errorf("%s: esperaba %d, obtuvo %d", c.nombre, c.esperado, code)
		}
	}
}
