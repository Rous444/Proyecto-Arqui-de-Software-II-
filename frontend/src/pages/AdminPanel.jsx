// Panel de administración: CRUD de canchas + gestión de reservas
import { useEffect, useState } from "react";
import {
  getAllBookings,
  updateBooking,
  deleteBooking,
  approveBooking,
  rejectBooking,
} from "@/api/bookings";
import {
  getAllCourts,
  createCourt,
  updateCourt,
  deleteCourt,
  syncCourtSearchIndex,
} from "@/api/adminCourts";
import { me } from "@/api/users";
import { Link } from "react-router-dom";

const EMPTY_COURT = {
  name: "",
  sport_type: "football",
  location: "",
  address: "",
  price_per_hour: "",
  description: "",
  is_available: true,
  owner_id: "",
};

const formatCourtLabel = (reservation) => {
  if (reservation.court?.name) {
    const loc = reservation.court.location ? ` · ${reservation.court.location}` : "";
    return `${reservation.court.name}${loc} (ID: ${reservation.court.id ?? reservation.court_id})`;
  }
  return `Cancha (ID: ${reservation.court_id})`;
};

const formatUserLabel = (reservation) => {
  if (reservation.user?.name) {
    return `${reservation.user.name} (ID: ${reservation.user.id ?? reservation.user_id})`;
  }
  if (reservation.user?.email) {
    return `${reservation.user.email} (ID: ${reservation.user_id})`;
  }
  return `Usuario (ID: ${reservation.user_id})`;
};

const addOneHour = (time) => {
  if (!time) return "";
  const [hours, minutes] = time.split(":").map(Number);
  if (Number.isNaN(hours) || Number.isNaN(minutes)) return "";
  const date = new Date(2000, 0, 1, hours, minutes);
  date.setHours(date.getHours() + 1);
  return date.toTimeString().slice(0, 5);
};

const isInvalidTimeRange = ({ start_time, end_time }) =>
  Boolean(start_time && end_time && end_time <= start_time);

export default function AdminPanel() {
  const [courts, setCourts] = useState([]);
  const [reservations, setReservations] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [isAdmin, setIsAdmin] = useState(false);
  const [editingCourtId, setEditingCourtId] = useState(null);
  const [courtForm, setCourtForm] = useState(EMPTY_COURT);
  const [showCourtForm, setShowCourtForm] = useState(false);
  const [editingBookingId, setEditingBookingId] = useState(null);
  const [editForm, setEditForm] = useState({
    date: "",
    start_time: "",
    end_time: "",
  });

  useEffect(() => {
    const checkAdmin = async () => {
      try {
        const user = await me();
        const admin = user?.role === "admin";
        setIsAdmin(admin);
        if (admin) {
          await Promise.all([fetchCourts(), fetchReservations()]);
        } else {
          setError("No tienes permisos de administrador");
        }
      } catch {
        setError("Error al verificar permisos");
      } finally {
        setLoading(false);
      }
    };
    checkAdmin();
  }, []);

  const fetchCourts = async () => {
    const data = await getAllCourts();
    setCourts(Array.isArray(data) ? data : []);
  };

  const fetchReservations = async () => {
    const data = await getAllBookings();
    setReservations(Array.isArray(data) ? data : data?.items || []);
  };

  const handleSaveCourt = async () => {
    try {
      const payload = {
        ...courtForm,
        price_per_hour: Number(courtForm.price_per_hour),
        owner_id: courtForm.owner_id ? Number(courtForm.owner_id) : undefined,
      };
      let savedCourt;
      if (editingCourtId) {
        savedCourt = await updateCourt(editingCourtId, payload);
        setCourts((current) =>
          current.map((court) => (court.id === editingCourtId ? savedCourt : court))
        );
      } else {
        savedCourt = await createCourt(payload);
        setCourts((current) => [...current, savedCourt]);
      }
      if (savedCourt?.id) {
        try {
          await syncCourtSearchIndex(savedCourt.id);
        } catch (syncErr) {
          console.warn("No se pudo sincronizar la cancha con search-api", syncErr);
        }
      }
      setShowCourtForm(false);
      setEditingCourtId(null);
      setCourtForm(EMPTY_COURT);
      await Promise.all([fetchCourts(), fetchReservations()]);
    } catch (err) {
      alert(err?.response?.data?.error ?? "Error al guardar cancha");
    }
  };

  const handleEditCourt = (court) => {
    setEditingCourtId(court.id);
    setCourtForm({
      name: court.name,
      sport_type: court.sport_type,
      location: court.location,
      address: court.address || "",
      price_per_hour: court.price_per_hour,
      description: court.description || "",
      is_available: court.is_available,
      owner_id: court.owner_id,
    });
    setShowCourtForm(true);
  };

  const handleDeleteCourt = async (id) => {
    if (!confirm("¿Eliminar esta cancha?")) return;
    try {
      await deleteCourt(id);
      await fetchCourts();
    } catch (err) {
      alert(err?.response?.data?.error ?? "Error al eliminar cancha");
    }
  };

  const handleEditBooking = (reservation) => {
    setEditingBookingId(reservation.id);
    const startDate = new Date(reservation.start_time);
    const endDate = new Date(reservation.end_time);
    setEditForm({
      date: startDate.toISOString().split("T")[0],
      start_time: startDate.toTimeString().slice(0, 5),
      end_time: endDate.toTimeString().slice(0, 5),
    });
  };

  const handleUpdateBooking = async (id) => {
    try {
      if (isInvalidTimeRange(editForm)) {
        alert("El horario hasta debe ser posterior al horario desde");
        return;
      }

      const startDateTime = new Date(`${editForm.date}T${editForm.start_time}`);
      const endDateTime = new Date(`${editForm.date}T${editForm.end_time}`);
      await updateBooking(id, {
        start_time: startDateTime.toISOString(),
        end_time: endDateTime.toISOString(),
      });
      setEditingBookingId(null);
      await fetchReservations();
    } catch (err) {
      alert(err?.response?.data?.error ?? "Error al actualizar reserva");
    }
  };

  const handleApprove = async (id) => {
    try {
      await approveBooking(id);
      await fetchReservations();
    } catch (err) {
      alert(err?.response?.data?.error ?? "Error al aprobar reserva");
    }
  };

  const handleReject = async (id) => {
    try {
      await rejectBooking(id);
      await fetchReservations();
    } catch (err) {
      alert(err?.response?.data?.error ?? "Error al rechazar reserva");
    }
  };

  const handleDeleteBooking = async (id) => {
    if (!confirm("¿Estás seguro de eliminar esta reserva?")) return;
    try {
      await deleteBooking(id);
      await fetchReservations();
    } catch (err) {
      alert(err?.response?.data?.error ?? "Error al eliminar reserva");
    }
  };

  if (loading)
    return (
      <main className="container">
        <p>Cargando...</p>
      </main>
    );
  if (error && !isAdmin)
    return (
      <main className="container">
        <p style={{ color: "tomato" }}>{error}</p>
      </main>
    );

  const minEndTime = addOneHour(editForm.start_time);
  const invalidBookingTimeRange = isInvalidTimeRange(editForm);

  return (
    <main className="container">
      <Link to="/" className="link-back">
        Volver
      </Link>
      <h1>Panel de Administración</h1>

      <section style={{ marginTop: 24 }}>
        <div className="row" style={{ justifyContent: "space-between", marginBottom: 12 }}>
          <h2>Canchas</h2>
          <button
            onClick={() => {
              setShowCourtForm(true);
              setEditingCourtId(null);
              setCourtForm(EMPTY_COURT);
            }}
          >
            Nueva cancha
          </button>
        </div>

        {showCourtForm && (
          <div className="card" style={{ marginBottom: 16 }}>
            <h3>{editingCourtId ? "Editar cancha" : "Crear cancha"}</h3>
            <div className="grid admin-court-form" style={{ gap: 8 }}>
              <input placeholder="Nombre" value={courtForm.name} onChange={(e) => setCourtForm({ ...courtForm, name: e.target.value })} />
              <select value={courtForm.sport_type} onChange={(e) => setCourtForm({ ...courtForm, sport_type: e.target.value })}>
                <option value="football">Fútbol</option>
                <option value="tennis">Tenis</option>
                <option value="padel">Pádel</option>
              </select>
              <input placeholder="Ciudad / ubicación" value={courtForm.location} onChange={(e) => setCourtForm({ ...courtForm, location: e.target.value })} />
              <input placeholder="Dirección" value={courtForm.address} onChange={(e) => setCourtForm({ ...courtForm, address: e.target.value })} />
              <input type="number" placeholder="Precio por hora" value={courtForm.price_per_hour} onChange={(e) => setCourtForm({ ...courtForm, price_per_hour: e.target.value })} />
              <input type="number" placeholder="Owner ID" value={courtForm.owner_id} onChange={(e) => setCourtForm({ ...courtForm, owner_id: e.target.value })} />
              <textarea placeholder="Descripción" value={courtForm.description} onChange={(e) => setCourtForm({ ...courtForm, description: e.target.value })} />
            </div>
            <div style={{ marginTop: 12 }}>
              <button onClick={handleSaveCourt}>Guardar</button>
              <button onClick={() => setShowCourtForm(false)} style={{ marginLeft: 8 }}>Cancelar</button>
            </div>
          </div>
        )}

        {courts.length === 0 ? (
          <p>No hay canchas registradas.</p>
        ) : (
          courts.map((court) => (
            <article key={court.id} className="card" style={{ marginBottom: 10 }}>
              <h3>{court.name}</h3>
              <p>{court.location} · {court.sport_type} · ${court.price_per_hour}/h</p>
              <button onClick={() => handleEditCourt(court)} style={{ marginRight: 8 }}>Editar</button>
              <button onClick={() => handleDeleteCourt(court.id)} style={{ color: "tomato" }}>Eliminar</button>
            </article>
          ))
        )}
      </section>

      <section style={{ marginTop: 32 }}>
        <h2>Reservas</h2>
        {error && <p style={{ color: "tomato" }}>{error}</p>}
        {reservations.length === 0 ? (
          <p>No hay reservas.</p>
        ) : (
          reservations.map((reservation) => (
            <article key={reservation.id} className="card" style={{ marginBottom: 10 }}>
              {editingBookingId === reservation.id ? (
                <div>
                  <h3>{formatCourtLabel(reservation)}</h3>
                  <input type="date" value={editForm.date} onChange={(e) => setEditForm({ ...editForm, date: e.target.value })} />
                  <input
                    type="time"
                    value={editForm.start_time}
                    onChange={(e) => {
                      const nextStart = e.target.value;
                      setEditForm((current) => {
                        const nextMinEnd = addOneHour(nextStart);
                        return {
                          ...current,
                          start_time: nextStart,
                          end_time:
                            current.end_time && current.end_time < nextMinEnd
                              ? nextMinEnd
                              : current.end_time,
                        };
                      });
                    }}
                  />
                  <input
                    type="time"
                    min={minEndTime}
                    value={editForm.end_time}
                    onChange={(e) => setEditForm({ ...editForm, end_time: e.target.value })}
                  />
                  {invalidBookingTimeRange && (
                    <p style={{ color: "tomato", margin: "8px 0 0" }}>
                      El horario hasta debe ser posterior al horario desde.
                    </p>
                  )}
                  <div style={{ marginTop: 8 }}>
                    <button
                      onClick={() => handleUpdateBooking(reservation.id)}
                      disabled={invalidBookingTimeRange}
                    >
                      Guardar
                    </button>
                    <button onClick={() => setEditingBookingId(null)} style={{ marginLeft: 8 }}>Cancelar</button>
                  </div>
                </div>
              ) : (
                <div>
                  <h3>{formatCourtLabel(reservation)}</h3>
                  {reservation.court?.description && (
                    <p style={{ margin: "4px 0", color: "var(--muted)" }}>
                      {reservation.court.description}
                    </p>
                  )}
                  <p>{formatUserLabel(reservation)}</p>
                  <p>Fecha: {new Date(reservation.date).toLocaleDateString()}</p>
                  <p>Horario: {new Date(reservation.start_time).toLocaleTimeString()} - {new Date(reservation.end_time).toLocaleTimeString()}</p>
                  <p>Estado: {reservation.status}</p>
                  {reservation.status === "pending" && (
                    <div style={{ margin: "8px 0" }}>
                      <button onClick={() => handleApprove(reservation.id)} style={{ marginRight: 8 }}>Aprobar</button>
                      <button onClick={() => handleReject(reservation.id)}>Rechazar</button>
                    </div>
                  )}
                  <button onClick={() => handleEditBooking(reservation)} style={{ marginRight: 8 }}>Actualizar</button>
                  <button onClick={() => handleDeleteBooking(reservation.id)} style={{ color: "tomato" }}>Eliminar</button>
                </div>
              )}
            </article>
          ))
        )}
      </section>
    </main>
  );
}
