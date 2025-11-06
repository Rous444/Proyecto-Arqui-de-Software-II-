export default function SearchBar({ q, setQ, onSearch }) {
  const handleKeyPress = (e) => {
    if (e.key === "Enter") {
      onSearch();
    }
  };

  return (
    <div style={{ display: "flex", gap: 8 }}>
      <input
        value={q}
        onChange={(e) => setQ(e.target.value)}
        onKeyPress={handleKeyPress}
        placeholder="cordoba, futbol5..."
      />
      <button onClick={onSearch}>Buscar</button>
    </div>
  );
}
