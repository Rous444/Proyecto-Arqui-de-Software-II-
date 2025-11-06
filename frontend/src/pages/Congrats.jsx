import { Link } from "react-router-dom";

export default function Congrats() {
  return (
    <main className="container">
      <h1>¡Reserva completada! 🎉</h1>
      <p>Tu reserva se ha realizado exitosamente.</p>
      <div style={{ marginTop: 20 }}>
        <Link to="/" style={{ marginRight: 12 }}>
          Volver al inicio
        </Link>
        <Link to="/my-actions">Ver mis reservas</Link>
      </div>
    </main>
  );
}
