//reservas del usuario
import { useEffect, useState } from "react";
import { getUserBookings } from "@/api/bookings";
import { Link } from "react-router-dom";

export default function MyActions() {
  const [reservations, setReservations] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  useEffect(() => {
    const fetchReservations = async () => {
      try {
        setLoading(true);
        const data = await getUserBookings();
        setReservations(Array.isArray(data) ? data : data?.items || []);
      } catch (err) {
        setError(err?.response?.data?.error ?? "Error al cargar reservas");
      } finally {
        setLoading(false);
      }
    };
    fetchReservations();
  }, []);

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
                {reservation.court?.name || `Cancha #${reservation.court_id}`}
              </h3>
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
              {reservation.court && (
                <p style={{ margin: "4px 0" }}>
                  {reservation.court.city} · {reservation.court.sport}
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

