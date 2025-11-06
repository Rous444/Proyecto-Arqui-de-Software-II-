// Mock API para desarrollo sin backend
import {
  mockCourts,
  mockReservations,
  generateMockSlots,
  mockUser,
  mockAdminUser,
} from "./mockData";

const MOCK_DELAY = 500; // Simular latencia de red

// Simular delay
const delay = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

// Buscar canchas
export const mockSearchCourts = async (query, params = {}) => {
  await delay(MOCK_DELAY);

  let filtered = [...mockCourts];

  // Filtrar por query
  if (query) {
    const q = query.toLowerCase();
    filtered = filtered.filter(
      (court) =>
        court.name.toLowerCase().includes(q) ||
        court.city.toLowerCase().includes(q) ||
        court.sport.toLowerCase().includes(q)
    );
  }

  // Ordenar
  if (params.sort === "price_asc") {
    filtered.sort((a, b) => a.price_per_hour - b.price_per_hour);
  } else if (params.sort === "price_desc") {
    filtered.sort((a, b) => b.price_per_hour - a.price_per_hour);
  }

  // Paginación
  const page = params.page || 1;
  const size = params.size || 10;
  const start = (page - 1) * size;
  const end = start + size;

  return {
    items: filtered.slice(start, end),
    total: filtered.length,
    page,
    size,
  };
};

// Obtener cancha por ID
export const mockGetCourt = async (id) => {
  await delay(MOCK_DELAY);
  const court = mockCourts.find((c) => c.id === parseInt(id));
  if (!court) throw new Error("Cancha no encontrada");
  return court;
};

// Disponibilidad
export const mockAvailability = async (courtId, params) => {
  await delay(MOCK_DELAY);
  return {
    slots: generateMockSlots(courtId),
  };
};

// Login
export const mockLogin = async (usernameOrEmail, password) => {
  await delay(MOCK_DELAY);

  // Simular login exitoso con cualquier credencial en modo mock
  // Aceptar cualquier string no vacío
  if (
    usernameOrEmail &&
    usernameOrEmail.trim() &&
    password &&
    password.trim()
  ) {
    // Si es admin, devolver admin user
    const isAdmin = usernameOrEmail.toLowerCase().includes("admin");
    return {
      token: "mock_token_" + (isAdmin ? "admin_" : "") + Date.now(),
      user: isAdmin ? mockAdminUser : mockUser,
    };
  }
  throw new Error("Credenciales inválidas");
};

// Registro
export const mockRegister = async (userData) => {
  await delay(MOCK_DELAY);
  return {
    id: Date.now(),
    ...userData,
  };
};

// Obtener usuario actual
export const mockMe = async () => {
  await delay(MOCK_DELAY);
  const token = localStorage.getItem("jwt");
  if (token && token.includes("admin")) {
    return mockAdminUser;
  }
  return mockUser;
};

// Crear reserva
export const mockReserve = async (payload) => {
  await delay(MOCK_DELAY);
  const newReservation = {
    id: Date.now(),
    ...payload,
    court: mockCourts.find((c) => c.id === payload.court_id),
    user: mockUser,
  };
  mockReservations.push(newReservation);
  return newReservation;
};

// Obtener reservas del usuario
export const mockGetUserReservations = async () => {
  await delay(MOCK_DELAY);
  return mockReservations.filter((r) => r.user_id === mockUser.id);
};

// Obtener todas las reservas (admin)
export const mockGetAllReservations = async () => {
  await delay(MOCK_DELAY);
  return mockReservations;
};

// Actualizar reserva
export const mockUpdateReservation = async (id, payload) => {
  await delay(MOCK_DELAY);
  const index = mockReservations.findIndex((r) => r.id === parseInt(id));
  if (index === -1) throw new Error("Reserva no encontrada");
  mockReservations[index] = { ...mockReservations[index], ...payload };
  return mockReservations[index];
};

// Eliminar reserva
export const mockDeleteReservation = async (id) => {
  await delay(MOCK_DELAY);
  const index = mockReservations.findIndex((r) => r.id === parseInt(id));
  if (index === -1) throw new Error("Reserva no encontrada");
  mockReservations.splice(index, 1);
  return { success: true };
};
