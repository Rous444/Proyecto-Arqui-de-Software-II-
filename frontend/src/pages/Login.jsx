import { useState } from "react";
import { login } from "@/api/users";
import { useAuth } from "@/store/auth.jsx";
import { useNavigate, Link } from "react-router-dom";

export default function Login() {
  const [usernameOrEmail, setUsernameOrEmail] = useState("");
  const [password, setPassword] = useState("");
  const [err, setErr] = useState(null);
  const [loading, setLoading] = useState(false);
  const { setJwt } = useAuth();
  const nav = useNavigate();

  const onSubmit = async (e) => {
    e.preventDefault();
    setErr(null);
    setLoading(true);
    try {
      const result = await login(usernameOrEmail, password);
      setJwt(result.token || result);
      nav("/");
    } catch (e2) {
      // Manejar errores tanto de axios como de errores simples
      const errorMessage =
        e2?.response?.data?.error || e2?.message || "Error al iniciar sesión";
      setErr(errorMessage);
    } finally {
      setLoading(false);
    }
  };

  return (
    <main
      className="container"
      style={{ display: "grid", placeItems: "center", minHeight: "70vh" }}
    >
      <div className="card" style={{ maxWidth: 420, width: "100%" }}>
        <h1>Ingresar</h1>
        <p style={{ marginTop: 0, color: "var(--muted)" }}>
          Accedé con tu cuenta para reservar
        </p>
        <form
          onSubmit={onSubmit}
          style={{ display: "grid", gap: 10, marginTop: 12 }}
        >
          <input
            placeholder="Usuario o Email"
            value={usernameOrEmail}
            onChange={(e) => setUsernameOrEmail(e.target.value)}
            required
          />
          <input
            placeholder="Contraseña"
            type="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            required
          />
          {err && <p style={{ color: "tomato", margin: "6px 0 0" }}>{err}</p>}
          <div
            className="row"
            style={{ justifyContent: "space-between", marginTop: 6 }}
          >
            <button type="submit" disabled={loading}>
              {loading ? "Entrando..." : "Entrar"}
            </button>
            <Link
              to="/register"
              className="btn-ghost"
              style={{ padding: "10px 12px", textDecoration: "none" }}
            >
              Crear cuenta
            </Link>
          </div>
        </form>
      </div>
    </main>
  );
}
