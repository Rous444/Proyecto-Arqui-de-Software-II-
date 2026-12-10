package tests

import (
	"strings"
	"testing"

	"users-api/internal/domain"
	"users-api/internal/service"
)

// mockUserRepository reemplaza a MySQL: guarda los usuarios en un map para
// probar la lógica del service sin base de datos.
type mockUserRepository struct {
	users  map[int]*domain.User
	nextID int
}

func newMockRepo() *mockUserRepository {
	return &mockUserRepository{users: map[int]*domain.User{}, nextID: 1}
}

func (m *mockUserRepository) Create(user *domain.User) error {
	user.ID = m.nextID
	m.nextID++
	copy := *user
	m.users[user.ID] = &copy
	return nil
}

func (m *mockUserRepository) GetByID(id int) (*domain.User, error) {
	if u, ok := m.users[id]; ok {
		copy := *u
		return &copy, nil
	}
	return nil, nil
}

func (m *mockUserRepository) GetByEmail(email string) (*domain.User, error) {
	for _, u := range m.users {
		if u.Email == email {
			copy := *u
			return &copy, nil
		}
	}
	return nil, nil
}

func (m *mockUserRepository) Update(id int, user *domain.User) error { m.users[id] = user; return nil }
func (m *mockUserRepository) Delete(id int) error                    { delete(m.users, id); return nil }
func (m *mockUserRepository) List() ([]*domain.User, error)          { return nil, nil }

func newUser(email string) *domain.CreateUserRequest {
	return &domain.CreateUserRequest{Email: email, Password: "secreto123", Name: "Ana", LastName: "Pérez"}
}

func TestCreateUser_HasheaLaPassword(t *testing.T) {
	repo := newMockRepo()
	svc := service.NewUserServiceWithRepository(repo)

	user, err := svc.CreateUser(newUser("ana@mail.com"))
	if err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}
	if user.Role != "user" {
		t.Errorf("rol esperado user, obtuvo %q", user.Role)
	}
	stored := repo.users[user.ID].Password
	if stored == "secreto123" || !strings.HasPrefix(stored, "$2a$") {
		t.Errorf("la contraseña debe guardarse con bcrypt, se guardó %q", stored)
	}
}

func TestCreateUser_ConCodigoDeInvitacionEsAdmin(t *testing.T) {
	t.Setenv("ADMIN_INVITE_CODE", "codigo-secreto")
	svc := service.NewUserServiceWithRepository(newMockRepo())

	req := newUser("admin@mail.com")
	req.AdminCode = "codigo-secreto"
	user, err := svc.CreateUser(req)
	if err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}
	if user.Role != "admin" {
		t.Errorf("rol esperado admin, obtuvo %q", user.Role)
	}
}

func TestCreateUser_EmailDuplicado(t *testing.T) {
	svc := service.NewUserServiceWithRepository(newMockRepo())
	svc.CreateUser(newUser("dup@mail.com"))

	if _, err := svc.CreateUser(newUser("dup@mail.com")); err == nil {
		t.Fatal("se esperaba error por email duplicado")
	}
}

func TestLogin_DevuelveToken(t *testing.T) {
	svc := service.NewUserServiceWithRepository(newMockRepo())
	svc.CreateUser(newUser("login@mail.com"))

	resp, err := svc.Login(&domain.LoginRequest{Email: "login@mail.com", Password: "secreto123"})
	if err != nil {
		t.Fatalf("el login falló: %v", err)
	}
	if resp.Token == "" {
		t.Error("el login debe devolver un token JWT")
	}
}

func TestLogin_PasswordIncorrecta(t *testing.T) {
	svc := service.NewUserServiceWithRepository(newMockRepo())
	svc.CreateUser(newUser("login@mail.com"))

	if _, err := svc.Login(&domain.LoginRequest{Email: "login@mail.com", Password: "otra"}); err == nil {
		t.Fatal("se esperaba error con contraseña incorrecta")
	}
}
