//detalle de cancha
import { useParams, useNavigate, Link } from "react-router-dom";
import { useEffect, useState } from "react";
import { getCourt, availability } from "@/api/courts";
import { createBooking } from "@/api/bookings";
import { me } from "@/api/users";

export default function Detail() {
  const { id } = useParams();
  const nav = useNavigate();
  const [court, setCourt] = useState(null);
  const [slots, setSlots] = useState([]);
  const [loading, setLoading] = useState(true);
  const [reserving, setReserving] = useState(false);
  const [error, setError] = useState(null);

  useEffect(() => {
    (async () => {
      if (!id) return;
      try {
        setLoading(true);
        const c = await getCourt(id);
        setCourt(c);
        // Using current date and next few days for availability
        const today = new Date();
        const nextWeek = new Date(today);
        nextWeek.setDate(today.getDate() + 7);
        const av = await availability(id, {
          from_date: today.toISOString().split("T")[0],
          to_date: nextWeek.toISOString().split("T")[0],
          slot_minutes: 60,
        });
        setSlots(av?.slots ?? []);
      } catch (err) {
        setError(err?.response?.data?.error ?? "Error al cargar la cancha");
      } finally {
        setLoading(false);
      }
    })();
  }, [id]);

  const onReserve = async (slot) => {
    try {
      setReserving(true);
      setError(null);
      // Obtener usuario actual
      const user = await me();
      if (!user || !user.id) {
        setError("Debes estar autenticado para realizar una reserva");
        return;
      }

      // Convertir fechas al formato esperado por el backend
      const dateTime = new Date(`${slot.date}T${slot.start}`);
      const endDateTime = new Date(`${slot.date}T${slot.end}`);

      await createBooking({
        court_id: id,
        user_id: user.id,
        owner_id: court.owner_id, // Usar el owner de la cancha en lugar del usuario
        price_per_hour: court.price_per_hour, // Enviar precio para que el servicio calcule total correctamente
        date: dateTime.toISOString(),
        start_time: dateTime.toISOString(),
        end_time: endDateTime.toISOString(),
      });
      nav("/congrats");
    } catch (err) {
      setError(err?.response?.data?.error ?? "Error al realizar la reserva");
    } finally {
      setReserving(false);
    }
  };

  if (loading)
    return (
      <main className="container">
        <div className="card">Cargando…</div>
      </main>
    );
  if (error && !court)
    return (
      <main className="container">
        <div className="card" style={{ color: "tomato" }}>
          {error}
        </div>
      </main>
    );
  if (!court)
    return (
      <main className="container">
        <div className="card">Cancha no encontrada</div>
      </main>
    );

  return (
    <main className="container">
      <div className="row" style={{ marginBottom: 12 }}>
        <Link to="/" className="link-back">
          Volver
        </Link>
      </div>

      <div className="card">
        <h2>
          {court.name} – {court.location || court.city}
        </h2>
        <p style={{ color: "var(--muted)" }}>
          {court.sport_type || court.sport} · ${court.price_per_hour}/h
        </p>
        {court.description && (
          <p style={{ marginTop: 12 }}>{court.description}</p>
        )}
        <hr />
        <h3>Disponibilidad</h3>
        {error && <p style={{ color: "tomato" }}>{error}</p>}

        {slots.length === 0 ? (
          <div className="card" style={{ marginTop: 10 }}>
            No hay horarios disponibles en los próximos días.
          </div>
        ) : (
          <div
            className="grid"
            style={{
              gridTemplateColumns: "repeat(auto-fill, minmax(220px,1fr))",
              marginTop: 10,
            }}
          >
            {slots.map((s, i) => (
              <div key={i} className="card" style={{ padding: 12 }}>
                <div style={{ fontWeight: 600 }}>{s.date}</div>
                <div style={{ margin: "6px 0" }}>
                  {s.start} – {s.end}
                </div>
                <button onClick={() => onReserve(s)} disabled={reserving}>
                  {reserving ? "Reservando..." : "Reservar"}
                </button>
              </div>
            ))}
          </div>
        )}
      </div>
    </main>
  );
}
