import { Link } from "react-router-dom";

export default function CourtCard({ court }) {
  if (!court) return null;
  return (
    <article
      style={{
        border: "1px solid #ddd",
        padding: 12,
        borderRadius: 12,
        marginBottom: 10,
      }}
    >
      <h3 style={{ margin: "4px 0" }}>{court.name}</h3>
      <p style={{ margin: 0 }}>
        {court.city} · {court.sport}
      </p>
      <p style={{ margin: "6px 0" }}>${court.price_per_hour}/h</p>
      <Link
        to={`/detail/${court.id}`}
        style={{ display: "inline-block", marginTop: 8 }}
      >
        Ver Detalles
      </Link>
    </article>
  );
}
