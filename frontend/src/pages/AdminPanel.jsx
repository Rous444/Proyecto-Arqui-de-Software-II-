//CRUD de canchas (owner)
import { useEffect, useState } from "react";
import {
  getAllReservations,
  updateReservation,
  deleteReservation,
} from "@/api/courts";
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
      const data = await getAllReservations();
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
    setEditForm({
      date: reservation.date,
      start_time: reservation.start_time,
      end_time: reservation.end_time,
    });
  };

  const handleUpdate = async (id) => {
    try {
      await updateReservation(id, editForm);
      setEditingId(null);
      await fetchReservations();
    } catch (err) {
      alert(err?.response?.data?.error ?? "Error al actualizar reserva");
    }
  };

  const handleDelete = async (id) => {
    if (!confirm("¿Estás seguro de eliminar esta reserva?")) return;
    try {
      await deleteReservation(id);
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
      <Link to="/" style={{ display: "inline-block", marginBottom: 12 }}>
        ← Volver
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
                    <strong>Fecha:</strong> {reservation.date}
                  </p>
                  <p style={{ margin: "4px 0" }}>
                    <strong>Horario:</strong> {reservation.start_time} -{" "}
                    {reservation.end_time}
                  </p>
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
