import { useState } from "react";
import { register } from "@/api/users";
import { useNavigate, Link } from "react-router-dom";

export default function Register() {
  const [formData, setFormData] = useState({
    email: "",
    name: "",
    lastname: "",
    password: "",
    adminCode: "",
  });
  const [err, setErr] = useState(null);
  const [loading, setLoading] = useState(false);
  const nav = useNavigate();

  const onSubmit = async (e) => {
    e.preventDefault();
    setErr(null);
    setLoading(true);
    try {
      // Convertir lastname a last_name para que coincida con el backend
      const userData = {
        email: formData.email,
        password: formData.password,
        name: formData.name,
        last_name: formData.lastname, // El backend espera last_name
        admin_code: formData.adminCode || undefined,
      };
      await register(userData);
      nav("/login");
    } catch (e2) {
      setErr(e2?.response?.data?.error ?? "Error al registrar usuario");
    } finally {
      setLoading(false);
    }
  };

  const handleChange = (e) => {
    setFormData({
      ...formData,
      [e.target.name]: e.target.value,
    });
  };

  return (
    <main className="container">
      <h1>Registro</h1>
      <form onSubmit={onSubmit}>
        <input
          name="email"
          type="email"
          placeholder="Email"
          value={formData.email}
          onChange={handleChange}
          required
        />
        <input
          name="adminCode"
          placeholder="Codigo de invitacion admin (opcional)"
          value={formData.adminCode}
          onChange={handleChange}
        />
        <input
          name="name"
          placeholder="Nombre"
          value={formData.name}
          onChange={handleChange}
          required
        />
        <input
          name="lastname"
          placeholder="Apellido"
          value={formData.lastname}
          onChange={handleChange}
          required
        />
        <input
          name="password"
          type="password"
          placeholder="Contraseña"
          value={formData.password}
          onChange={handleChange}
          required
        />
        {err && <p style={{ color: "tomato" }}>{err}</p>}
        <button type="submit" disabled={loading}>
          {loading ? "Registrando..." : "Registrarse"}
        </button>
        <p style={{ marginTop: 12, textAlign: "center" }}>
          ¿Ya tienes cuenta? <Link to="/login">Inicia sesión aquí</Link>
        </p>
      </form>
    </main>
  );
}
