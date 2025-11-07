//CRUD de canchas (owner)
import { useEffect, useState } from "react";
import {
  getAllBookings,
  updateBooking,
  deleteBooking,
  approveBooking,
  rejectBooking,
} from "@/api/bookings";
import { me } from "@/api/users";
import { Link } from "react-router-dom";

export default function AdminPanel() {
  const [reservations, setReservations] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [isAdmin, setIsAdmin] = useState(false);
  const [editingId, setEditingId] = useState(null);
  const [editForm, setEditForm] = useState({
    date: "",
    start_time: "",
    end_time: "",
  });

  useEffect(() => {
    const checkAdmin = async () => {
      try {
        const user = await me();
        setIsAdmin(user?.role === "admin" || user?.is_admin === true);
        if (user?.role === "admin" || user?.is_admin === true) {
          await fetchReservations();
        } else {
          setError("No tienes permisos de administrador");
        }
      } catch (err) {
        setError("Error al verificar permisos");
      } finally {
        setLoading(false);
      }
    };
    checkAdmin();
  }, []);

  const fetchReservations = async () => {
    try {
      setLoading(true);
      const data = await getAllBookings();
      setReservations(Array.isArray(data) ? data : data?.items || []);
      setError(null);
    } catch (err) {
      setError(err?.response?.data?.error ?? "Error al cargar reservas");
    } finally {
      setLoading(false);
    }
  };

  const handleEdit = (reservation) => {
    setEditingId(reservation.id);
    const startDate = new Date(reservation.start_time);
    const endDate = new Date(reservation.end_time);
    setEditForm({
      date: startDate.toISOString().split('T')[0],
      start_time: startDate.toTimeString().slice(0, 5),
      end_time: endDate.toTimeString().slice(0, 5),
    });
  };

  const handleUpdate = async (id) => {
    try {
      // Convertir fechas al formato ISO esperado por el backend
      const startDateTime = new Date(`${editForm.date}T${editForm.start_time}`);
      const endDateTime = new Date(`${editForm.date}T${editForm.end_time}`);
      
      await updateBooking(id, {
        start_time: startDateTime.toISOString(),
        end_time: endDateTime.toISOString(),
      });
      setEditingId(null);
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

  const handleDelete = async (id) => {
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

  return (
    <main className="container">
      <Link to="/" className="link-back">
        Volver
      </Link>
      <h1>Panel de Administración</h1>
      <h2>Todas las Reservas</h2>
      {error && <p style={{ color: "tomato" }}>{error}</p>}
      {reservations.length === 0 ? (
        <p>No hay reservas.</p>
      ) : (
        <section>
          {reservations.map((reservation) => (
            <article
              key={reservation.id}
              style={{
                border: "1px solid #ddd",
                padding: 12,
                borderRadius: 12,
                marginBottom: 10,
              }}
            >
              {editingId === reservation.id ? (
                <div>
                  <h3 style={{ margin: "4px 0" }}>
                    {reservation.court?.name ||
                      `Cancha #${reservation.court_id}`}
                  </h3>
                  <p style={{ margin: "4px 0" }}>
                    <strong>Usuario:</strong>{" "}
                    {reservation.user?.username ||
                      reservation.user?.email ||
                      `Usuario #${reservation.user_id}`}
                  </p>
                  <div style={{ marginTop: 8 }}>
                    <input
                      type="date"
                      value={editForm.date}
                      onChange={(e) =>
                        setEditForm({ ...editForm, date: e.target.value })
                      }
                      style={{ marginRight: 8, marginBottom: 8 }}
                    />
                    <input
                      type="time"
                      value={editForm.start_time}
                      onChange={(e) =>
                        setEditForm({ ...editForm, start_time: e.target.value })
                      }
                      style={{ marginRight: 8, marginBottom: 8 }}
                    />
                    <input
                      type="time"
                      value={editForm.end_time}
                      onChange={(e) =>
                        setEditForm({ ...editForm, end_time: e.target.value })
                      }
                      style={{ marginRight: 8, marginBottom: 8 }}
                    />
                  </div>
                  <div style={{ marginTop: 8 }}>
                    <button onClick={() => handleUpdate(reservation.id)}>
                      Guardar
                    </button>
                    <button
                      onClick={() => setEditingId(null)}
                      style={{ marginLeft: 8 }}
                    >
                      Cancelar
                    </button>
                  </div>
                </div>
              ) : (
                <div>
                  <h3 style={{ margin: "4px 0" }}>
                    {reservation.court?.name ||
                      `Cancha #${reservation.court_id}`}
                  </h3>
                  <p style={{ margin: "4px 0" }}>
                    <strong>Usuario:</strong>{" "}
                    {reservation.user?.username ||
                      reservation.user?.email ||
                      `Usuario #${reservation.user_id}`}
                  </p>
                  <p style={{ margin: "4px 0" }}>
                    <strong>Fecha:</strong> {new Date(reservation.date).toLocaleDateString()}
                  </p>
                  <p style={{ margin: "4px 0" }}>
                    <strong>Horario:</strong> {new Date(reservation.start_time).toLocaleTimeString()} -{" "}
                    {new Date(reservation.end_time).toLocaleTimeString()}
                  </p>
                  {reservation.status && (
                    <p style={{ margin: "4px 0" }}>
                      <strong>Estado:</strong> {reservation.status}
                    </p>
                  )}
                  {reservation.status === "pending" && (
                    <div style={{ margin: '8px 0' }}>
                      {reservation.pending ? (
                        <p style={{ margin: '4px 0', color: '#1d5af2' }}>Solicitud de cambio pendiente.</p>
                      ) : (
                        <p style={{ margin: '4px 0' }}>Reserva pendiente de aprobación.</p>
                      )}
                      <button
                        onClick={() => handleApprove(reservation.id)}
                        style={{ marginRight: 8, background: '#1d5af2', color: '#fff' }}
                      >
                        Aprobar
                      </button>
                      <button
                        onClick={() => handleReject(reservation.id)}
                        style={{ background: '#eee', color: '#333' }}
                      >
                        Rechazar
                      </button>
                    </div>
                  )}
                  {reservation.court && (
                    <p style={{ margin: "4px 0" }}>
                      {reservation.court.city} · {reservation.court.sport}
                    </p>
                  )}
                  <div style={{ marginTop: 8 }}>
                    <button
                      onClick={() => handleEdit(reservation)}
                      style={{ marginRight: 8 }}
                    >
                      Actualizar
                    </button>
                    <button
                      onClick={() => handleDelete(reservation.id)}
                      style={{ color: "tomato" }}
                    >
                      Eliminar
                    </button>
                  </div>
                </div>
              )}
            </article>
          ))}
        </section>
      )}
    </main>
  );
}

