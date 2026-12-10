package tests

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"bookings-api/pkg/middleware"

	"github.com/golang-jwt/jwt/v5"
)

const testSecret = "secreto-de-test"

// firmarToken arma un JWT HS256 como el que emite users-api en el login.
func firmarToken(t *testing.T, secret string, claims jwt.MapClaims) string {
	t.Helper()
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("error firmando token: %v", err)
	}
	return token
}

func claimsValidos(id int, role string) jwt.MapClaims {
	return jwt.MapClaims{
		"id":    id,
		"email": "test@test.com",
		"role":  role,
		"exp":   time.Now().Add(time.Hour).Unix(),
	}
}

// handlerOK responde 200 y guarda el usuario que dejó el middleware en el contexto.
func handlerOK(user **middleware.AuthUser) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if u, ok := middleware.GetAuthUser(r.Context()); ok {
			*user = u
		}
		w.WriteHeader(http.StatusOK)
	})
}

func hacerRequest(handler http.Handler, authHeader string) int {
	req := httptest.NewRequest(http.MethodGet, "/api/bookings", nil)
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec.Code
}

// Autenticación: el token tiene que existir, venir como Bearer, estar firmado
// con nuestro secreto, con HS256 y sin vencer.
func TestAuthMiddleware_RechazaTokensInvalidos(t *testing.T) {
	t.Setenv("JWT_SECRET", testSecret)
	var user *middleware.AuthUser
	handler := middleware.AuthMiddleware(handlerOK(&user))

	vencido := claimsValidos(1, "user")
	vencido["exp"] = time.Now().Add(-time.Hour).Unix()

	sinExp := claimsValidos(1, "user")
	delete(sinExp, "exp")

	sinID := claimsValidos(1, "user")
	delete(sinID, "id")

	noneToken, _ := jwt.NewWithClaims(jwt.SigningMethodNone, claimsValidos(1, "admin")).SignedString(jwt.UnsafeAllowNoneSignatureType)

	casos := map[string]string{
		"sin header":       "",
		"sin Bearer":       firmarToken(t, testSecret, claimsValidos(1, "user")),
		"basura":           "Bearer abc.def.ghi",
		"firmado con otro": "Bearer " + firmarToken(t, "otro-secreto", claimsValidos(1, "admin")),
		"vencido":          "Bearer " + firmarToken(t, testSecret, vencido),
		"sin exp":          "Bearer " + firmarToken(t, testSecret, sinExp),
		"sin id":           "Bearer " + firmarToken(t, testSecret, sinID),
		"algoritmo none":   "Bearer " + noneToken,
	}

	for nombre, header := range casos {
		if code := hacerRequest(handler, header); code != http.StatusUnauthorized {
			t.Errorf("%s: esperaba 401, obtuvo %d", nombre, code)
		}
	}
	if user != nil {
		t.Error("ningún token inválido debería llegar al handler")
	}
}

func TestAuthMiddleware_TokenValidoCargaUsuario(t *testing.T) {
	t.Setenv("JWT_SECRET", testSecret)
	var user *middleware.AuthUser
	handler := middleware.AuthMiddleware(handlerOK(&user))

	code := hacerRequest(handler, "Bearer "+firmarToken(t, testSecret, claimsValidos(42, "user")))
	if code != http.StatusOK {
		t.Fatalf("token válido: esperaba 200, obtuvo %d", code)
	}
	if user == nil || user.ID != 42 || user.Role != "user" {
		t.Errorf("el usuario del contexto no coincide con el token: %+v", user)
	}
}

// Autorización: AdminOnly deja pasar solo a role=admin (401 sin login, 403 sin permiso).
func TestAdminOnlyMiddleware(t *testing.T) {
	t.Setenv("JWT_SECRET", testSecret)
	var user *middleware.AuthUser
	handler := middleware.AuthMiddleware(middleware.AdminOnlyMiddleware(handlerOK(&user)))

	if code := hacerRequest(handler, ""); code != http.StatusUnauthorized {
		t.Errorf("sin token: esperaba 401, obtuvo %d", code)
	}
	if code := hacerRequest(handler, "Bearer "+firmarToken(t, testSecret, claimsValidos(5, "user"))); code != http.StatusForbidden {
		t.Errorf("usuario común: esperaba 403, obtuvo %d", code)
	}
	if code := hacerRequest(handler, "Bearer "+firmarToken(t, testSecret, claimsValidos(1, "admin"))); code != http.StatusOK {
		t.Errorf("admin: esperaba 200, obtuvo %d", code)
	}
}
