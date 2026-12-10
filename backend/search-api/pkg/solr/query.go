package solr

import (
	"strings"
	"unicode"
)

// accentReplacer quita tildes y diéresis del español para que "Fútbol" y "futbol"
// se indexen y se busquen igual.
var accentReplacer = strings.NewReplacer(
	"á", "a", "à", "a", "ä", "a", "â", "a",
	"é", "e", "è", "e", "ë", "e", "ê", "e",
	"í", "i", "ì", "i", "ï", "i", "î", "i",
	"ó", "o", "ò", "o", "ö", "o", "ô", "o",
	"ú", "u", "ù", "u", "ü", "u", "û", "u",
	"ñ", "n", "ç", "c",
)

// sportSynonyms agrega al texto indexado las palabras en español y variantes
// de cada deporte, así buscar "futbol" encuentra canchas con sport_type "football".
var sportSynonyms = map[string]string{
	"football": "football futbol soccer",
	"tennis":   "tennis tenis",
	"padel":    "padel paddle",
}

// specialChars son los caracteres con significado en la sintaxis de consultas de Solr.
const specialChars = `\+-!():^[]"{}~*?|&/;`

// Normalize pasa a minúsculas y quita acentos.
func Normalize(s string) string {
	return accentReplacer.Replace(strings.ToLower(s))
}

// EscapeTerm escapa los caracteres especiales de Solr y los espacios para que
// el texto del usuario se trate como texto literal y nunca como sintaxis.
func EscapeTerm(s string) string {
	var b strings.Builder
	for _, r := range s {
		if strings.ContainsRune(specialChars, r) || unicode.IsSpace(r) {
			b.WriteRune('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}

// Terms normaliza el texto y lo separa en palabras: corta en todo lo que no sea
// letra o número, y separa letras de números ("futbol5" -> "futbol", "5").
func Terms(s string) []string {
	norm := Normalize(s)
	var terms []string
	var cur []rune
	flush := func() {
		if len(cur) > 0 {
			terms = append(terms, string(cur))
			cur = cur[:0]
		}
	}
	for _, r := range norm {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			flush()
			continue
		}
		if len(cur) > 0 && unicode.IsDigit(r) != unicode.IsDigit(cur[len(cur)-1]) {
			flush()
		}
		cur = append(cur, r)
	}
	flush()
	return terms
}

// PrefixQuery arma una consulta donde todas las palabras tienen que aparecer en
// el campo, cada una como prefijo: "cancha cord" -> field:(cancha* AND cord*).
// Los prefijos usan el índice invertido; los comodines al principio (*texto*)
// obligan a Solr a recorrer todos los términos. Devuelve "" si no hay palabras.
func PrefixQuery(field, text string) string {
	terms := Terms(text)
	if len(terms) == 0 {
		return ""
	}
	parts := make([]string, len(terms))
	for i, t := range terms {
		parts[i] = EscapeTerm(t) + "*"
	}
	return field + ":(" + strings.Join(parts, " AND ") + ")"
}

// BuildSearchText arma el campo search_text: nombre, descripción, ubicación,
// dirección y sinónimos del deporte, todo normalizado sin acentos.
func BuildSearchText(doc SolrDocument) string {
	parts := []string{doc.Name, doc.Description, doc.Location, doc.Address, doc.SportType}
	if syn, ok := sportSynonyms[strings.ToLower(doc.SportType)]; ok {
		parts = append(parts, syn)
	}
	return strings.Join(Terms(strings.Join(parts, " ")), " ")
}
