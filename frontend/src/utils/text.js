// ✅ Normaliza: quita acentos y pasa a minúsculas
export function normalizeQuery(q = "") {
  return String(q)
    .normalize("NFD")
    .replace(/[\u0300-\u036f]/g, "")
    .toLowerCase()
    .trim();
}
export const norm = (s = "") => normalizeQuery(String(s));

// ✅ Variantes/sinónimos ultra simples
export function expandQuery(raw = "") {
  const q = normalizeQuery(raw);
  if (!q) return [];

  const out = new Set([q]);

  // futbol / fútbol -> f5 / cinco / futbol5
  if (q.includes("futbol")) {
    out.add(q.replace("futbol", "futbol 5"));
    out.add(q.replace("futbol", "futbol5"));
    out.add(q.replace("futbol", "f5"));
    out.add(q.replace("futbol", "cinco"));
  }

  // tenis -> tennis (por si acaso)
  if (q.includes("tenis")) out.add(q.replace("tenis", "tennis"));

  // paddle/padel
  if (q.includes("padel")) out.add(q.replace("padel", "paddle"));
  if (q.includes("paddle")) out.add(q.replace("paddle", "padel"));

  return Array.from(out);
}
