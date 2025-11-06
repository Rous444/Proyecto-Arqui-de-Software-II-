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
    <main className="container">
      <h1>Ingresar</h1>
      <form onSubmit={onSubmit}>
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
        {err && <p style={{ color: "tomato" }}>{err}</p>}
        <button type="submit" disabled={loading}>
          {loading ? "Entrando..." : "Entrar"}
        </button>
        <p style={{ marginTop: 12, textAlign: "center" }}>
          ¿No tienes cuenta? <Link to="/register">Regístrate aquí</Link>
        </p>
      </form>
    </main>
  );
}
