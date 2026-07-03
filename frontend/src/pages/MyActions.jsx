//reservas del usuario
import { useEffect, useState } from "react";
import { getUserBookings, requestChangeBooking } from "@/api/bookings";
import { me } from "@/api/users";
import { Link } from "react-router-dom";

export default function MyActions() {
  const [reservations, setReservations] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [busyId, setBusyId] = useState(null);
  const [currentUser, setCurrentUser] = useState(null);

  useEffect(() => {
    const fetchReservations = async () => {
      try {
        setLoading(true);
        // Obtener usuario actual
        const user = await me();
        setCurrentUser(user);
        
        // Obtener solo las reservas del usuario actual
        // Asegurarnos de que user.id existe
        if (!user || !user.id) {
          setError("No se pudo obtener el ID del usuario");
          setLoading(false);
          return;
        }
        
        const data = await getUserBookings(user.id);
        setReservations(Array.isArray(data) ? data : data?.items || []);
      } catch (err) {
        console.error("Error cargando reservas:", err);
        setError(err?.response?.data?.error ?? err?.message ?? "Error al cargar reservas");
      } finally {
        setLoading(false);
      }
    };
    fetchReservations();
  }, []);

  const onRequestChange = async (id) => {
    try {
      setBusyId(id);
      // Por ahora enviamos mismos horarios (UI para elegir nuevos horarios pendiente)
      const target = reservations.find(r => r.id === id);
      await requestChangeBooking(id, {
        user_id: target.user_id,
        start_time: target.start_time,
        end_time: target.end_time
      });
      setReservations(prev => prev.map(r => r.id === id ? { ...r, pending: true } : r));
    } catch (err) {
      setError(err?.response?.data?.error ?? "Error al solicitar cambio");
    } finally {
      setBusyId(null);
    }
  };

  if (loading)
    return (
      <main className="container">
        <p>Cargando...</p>
      </main>
    );
  if (error)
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
      <h1>Mis Reservas</h1>
      {reservations.length === 0 ? (
        <p>No tienes reservas aún.</p>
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
              <h3 style={{ margin: "4px 0" }}>
                {reservation.court?.name
                  ? `${reservation.court.name}${reservation.court.location ? ` · ${reservation.court.location}` : ""} (ID: ${reservation.court.id ?? reservation.court_id})`
                  : `Cancha (ID: ${reservation.court_id})`}
              </h3>
              {reservation.court?.description && (
                <p style={{ margin: "4px 0", color: "var(--muted)" }}>
                  {reservation.court.description}
                </p>
              )}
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
              {reservation.status === "pending" && !reservation.pending && (
                <button
                  className="btn"
                  onClick={() => onRequestChange(reservation.id)}
                  disabled={!!busyId}
                  style={{ marginRight: 8 }}
                >
                  {busyId === reservation.id ? "Enviando…" : "Solicitar cambio"}
                </button>
              )}
              {reservation.pending && (
                <p style={{ margin: "4px 0", color: '#1d5af2' }}>Cambio solicitado, esperando aprobación del admin.</p>
              )}
              {reservation.court && (
                <p style={{ margin: "4px 0" }}>
                  {reservation.court.sport_type || reservation.court.sport}
                  {reservation.court.location ? ` · ${reservation.court.location}` : ""}
                </p>
              )}
              <Link
                to={`/detail/${reservation.court_id}`}
                className="link-btn btn-outline btn-small"
                style={{ marginTop: 8 }}
              >
                Modificar reserva
              </Link>
            </article>
          ))}
        </section>
      )}
    </main>
  );
}

