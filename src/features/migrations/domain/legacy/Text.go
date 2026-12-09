package legacy

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
)

var (
	spaces       = regexp.MustCompile(`[ \t\x{00a0}]+`)
	emailPattern = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
	digitsAtEnd  = regexp.MustCompile(`(\d+)\s*$`)
	rfcPattern   = regexp.MustCompile(`^[A-ZÑ&]{3,4}\d{6}[A-Z0-9]{3}$`)
	accents      = strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n")
)

const dateLayout = "2006-01-02"

// Tidy limpia un texto de una línea: sin espacios de más y, si queda vacío, nil.
func Tidy(value string, log *Log) *string {
	return tidy(value, false, log)
}

// TidyMultiline conserva los saltos de línea (notas largas).
func TidyMultiline(value string, log *Log) *string {
	return tidy(value, true, log)
}

func tidy(value string, multiline bool, log *Log) *string {
	text := strings.ReplaceAll(value, "\x00", "")
	if multiline {
		lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
		for i, line := range lines {
			lines[i] = strings.TrimSpace(spaces.ReplaceAllString(line, " "))
		}
		text = strings.TrimSpace(strings.Join(lines, "\n"))
	} else {
		text = strings.Join(strings.Fields(strings.ReplaceAll(text, " ", " ")), " ")
	}

	if text == "" {
		if value == "" {
			log.Fixed("Textos vacíos ('') guardados como vacíos reales (NULL)")
		} else {
			log.Fixed("Textos con solo espacios guardados como vacíos")
		}

		return nil
	}
	if text != value {
		log.Fixed("Textos con espacios sobrantes")
	}

	return &text
}

// Text es Tidy cuando el campo es obligatorio: si queda vacío usa `fallback`.
func Text(value string, fallback string, log *Log) string {
	if text := Tidy(value, log); text != nil {
		return *text
	}

	return fallback
}

// Email devuelve el correo en minúsculas; si no tiene forma de correo, nil.
func Email(value string, owner string, log *Log) *string {
	text := Tidy(value, log)
	if text == nil {
		return nil
	}

	email := strings.ToLower(*text)
	if !emailPattern.MatchString(email) {
		log.Warn(owner + ": el correo «" + email + "» no es válido y se omitió.")
		log.Fixed("Correos inválidos omitidos")

		return nil
	}

	return &email
}

// RFC lo deja en mayúsculas y sin espacios ni guiones; si pasa de 13 caracteres lo omite.
func RFC(value string, owner string, log *Log) *string {
	text := Tidy(value, log)
	if text == nil {
		return nil
	}

	rfc := strings.ToUpper(strings.NewReplacer(" ", "", "-", "").Replace(*text))
	if len([]rune(rfc)) > 13 {
		log.Warn(owner + ": el RFC «" + rfc + "» tiene más de 13 caracteres y se omitió.")
		log.Fixed("RFC demasiado largos omitidos")

		return nil
	}
	if !rfcPattern.MatchString(rfc) {
		log.Warn(owner + ": el RFC «" + rfc + "» no tiene el formato habitual; revísalo.")
	}

	return &rfc
}

// Fold pasa a minúsculas y sin acentos, para comparar nombres como lo haría una persona.
func Fold(value string) string {
	return accents.Replace(strings.ToLower(strings.TrimSpace(value)))
}

// ParseDate lee AAAA-MM-DD, exige que el día exista y que el año sea razonable (1900-2100).
func ParseDate(value string) (time.Time, bool) {
	date, err := time.Parse(dateLayout, strings.TrimSpace(value))
	if err != nil || date.Year() < 1900 || date.Year() > 2100 {
		return time.Time{}, false
	}

	return date, true
}

// ParseTimestamp lee una fecha ISO; si no es válida devuelve nil (la base usará su valor por defecto).
func ParseTimestamp(value string) *time.Time {
	parsed, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(value))
	if err != nil {
		return nil
	}

	return &parsed
}

func Round2(value float64) float64 { return math.Round(value*100) / 100 }

func Round3(value float64) float64 { return math.Round(value*1000) / 1000 }

func finite(value float64) bool { return !math.IsNaN(value) && !math.IsInf(value, 0) }

// Topes que caben en las columnas NUMERIC(14,2) y NUMERIC(14,3) con margen.
const (
	maxMoney    = 1e11
	maxQuantity = 1e10
)

// ValidMoney: un importe que no es negativo ni excede lo que cabe en la base.
func ValidMoney(value float64) bool { return finite(value) && value >= 0 && value < maxMoney }

// PositiveMoney: mayor que 0 ya redondeado a centavos (0.004 sería 0 y la base lo rechazaría).
func PositiveMoney(value float64) bool { return ValidMoney(value) && Round2(value) > 0 }

// PositiveQuantity: mayor que 0 ya redondeado a la escala de la columna (3 decimales).
func PositiveQuantity(value float64) bool {
	return finite(value) && value < maxQuantity && Round3(value) > 0
}

// RoundsToZero: un importe distinto de cero que al redondearse a centavos es 0 (ruido, no dinero).
func RoundsToZero(value float64) bool { return finite(value) && Round2(value) == 0 }

// FolioNumber saca el número de un folio como "PRD-004" (4); sin dígitos devuelve false.
func FolioNumber(folio string) (int, bool) {
	match := digitsAtEnd.FindStringSubmatch(folio)
	if match == nil {
		return 0, false
	}
	number, err := strconv.Atoi(match[1])

	// El número va a una columna INTEGER: un folio con demasiados dígitos no es un folio.
	return number, err == nil && number < 1_000_000_000
}

func isLetter(r rune) bool { return unicode.IsLetter(r) }

// ValidKey: los ids del respaldo solo pueden llevar letras, números, guion y guion bajo.
func ValidKey(value string) bool {
	if value == "" || len(value) > 80 {
		return false
	}
	for _, r := range value {
		if !isLetter(r) && !unicode.IsDigit(r) && r != '-' && r != '_' && r != '|' && r != ':' {
			return false
		}
	}

	return true
}
