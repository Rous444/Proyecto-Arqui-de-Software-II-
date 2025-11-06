// Mock data para desarrollo sin backend
export const mockCourts = [
  {
    id: 1,
    name: "Cancha de Fútbol 5 - Centro",
    city: "Córdoba",
    sport: "Fútbol 5",
    price_per_hour: 2500,
    description:
      "Cancha techada con césped sintético, iluminación LED y vestuarios.",
  },
  {
    id: 2,
    name: "Cancha de Tenis - Parque",
    city: "Córdoba",
    sport: "Tenis",
    price_per_hour: 2000,
    description: "Cancha de polvo de ladrillo, con red profesional.",
  },
  {
    id: 3,
    name: "Cancha de Fútbol 11 - Norte",
    city: "Córdoba",
    sport: "Fútbol 11",
    price_per_hour: 5000,
    description: "Campo de césped natural, ideal para partidos oficiales.",
  },
  {
    id: 4,
    name: "Cancha de Básquet - SportClub",
    city: "Córdoba",
    sport: "Básquet",
    price_per_hour: 3000,
    description: "Cancha techada con piso de parquet profesional.",
  },
  {
    id: 5,
    name: "Cancha de Paddle - Sur",
    city: "Córdoba",
    sport: "Paddle",
    price_per_hour: 1800,
    description: "Cancha cubierta con iluminación y calefacción.",
  },
];

export const mockReservations = [
  {
    id: 1,
    court_id: 1,
    court: mockCourts[0],
    date: "2025-01-15",
    start_time: "18:00",
    end_time: "19:00",
    user_id: 1,
    user: {
      id: 1,
      username: "demo_user",
      email: "demo@example.com",
    },
  },
  {
    id: 2,
    court_id: 2,
    court: mockCourts[1],
    date: "2025-01-16",
    start_time: "10:00",
    end_time: "11:00",
    user_id: 1,
    user: {
      id: 1,
      username: "demo_user",
      email: "demo@example.com",
    },
  },
];

// Generar slots de disponibilidad para los próximos 7 días
export const generateMockSlots = (courtId) => {
  const slots = [];
  const today = new Date();

  for (let day = 0; day < 7; day++) {
    const date = new Date(today);
    date.setDate(today.getDate() + day);
    const dateStr = date.toISOString().split("T")[0];

    // Generar slots de hora en hora desde las 8:00 hasta las 22:00
    for (let hour = 8; hour < 22; hour++) {
      const startTime = `${hour.toString().padStart(2, "0")}:00`;
      const endTime = `${(hour + 1).toString().padStart(2, "0")}:00`;

      slots.push({
        date: dateStr,
        start: startTime,
        end: endTime,
      });
    }
  }

  return slots;
};

// Mock user data
export const mockUser = {
  id: 1,
  username: "demo_user",
  email: "demo@example.com",
  name: "Usuario",
  lastname: "Demo",
  role: "user",
};

export const mockAdminUser = {
  id: 2,
  username: "admin",
  email: "admin@example.com",
  name: "Admin",
  lastname: "User",
  role: "admin",
};
