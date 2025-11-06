//detalle de cancha
import { useParams, useNavigate, Link } from "react-router-dom";
import { useEffect, useState } from "react";
import { getCourt, availability, reserve } from "@/api/courts";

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

        const fromDate = today.toISOString().split("T")[0];
        const toDate = nextWeek.toISOString().split("T")[0];

        const av = await availability(id, {
          from_date: fromDate,
          to_date: toDate,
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
      await reserve({
        court_id: id,
        date: slot.date,
        start_time: slot.start,
        end_time: slot.end,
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
        <p>Cargando...</p>
      </main>
    );
  if (error && !court)
    return (
      <main className="container">
        <p style={{ color: "tomato" }}>{error}</p>
      </main>
    );
  if (!court)
    return (
      <main className="container">
        <p>Cancha no encontrada</p>
      </main>
    );

  return (
    <main className="container">
      <Link to="/" style={{ display: "inline-block", marginBottom: 12 }}>
        ← Volver
      </Link>
      <h2>
        {court.name} – {court.city}
      </h2>
      <p>
        {court.sport} · ${court.price_per_hour}/h
      </p>
      {court.description && (
        <p style={{ marginTop: 12 }}>{court.description}</p>
      )}
      <h3 style={{ marginTop: 24 }}>Disponibilidad</h3>
      {error && <p style={{ color: "tomato" }}>{error}</p>}
      {slots.length === 0 ? (
        <p>No hay horarios disponibles en los próximos días.</p>
      ) : (
        <ul style={{ listStyle: "none", padding: 0 }}>
          {slots.map((s, i) => (
            <li
              key={i}
              style={{
                border: "1px solid #ddd",
                padding: 12,
                borderRadius: 8,
                marginBottom: 8,
                display: "flex",
                justifyContent: "space-between",
                alignItems: "center",
              }}
            >
              <div>
                <strong>{s.date}</strong> {s.start}-{s.end}
              </div>
              <button onClick={() => onReserve(s)} disabled={reserving}>
                {reserving ? "Reservando..." : "Reservar"}
              </button>
            </li>
          ))}
        </ul>
      )}
    </main>
  );
}
