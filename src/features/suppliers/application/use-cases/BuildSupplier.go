package usecases

import (
	"regexp"
	"strings"

	"AlsaMedic-Api/src/features/suppliers/domain/entities"
)

var (
	emailPattern = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
	rfcPattern   = regexp.MustCompile(`^[A-ZÑ&]{3,4}[0-9]{6}[A-Z0-9]{3}$`)
)

// buildSupplier aplica las reglas de negocio de un suppliere: texto recortado,
// vacío como ausente, RFC en mayúsculas, y nombre, correo y RFC válidos.
func buildSupplier(name string, contact, phone, email, rfc, address, notes *string) (*entities.Supplier, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, ErrNameRequired
	}

	supplier := &entities.Supplier{
		Name:    name,
		Contact: cleanOptional(contact),
		Phone:   cleanOptional(phone),
		Email:   cleanOptional(email),
		RFC:     cleanOptional(rfc),
		Address: cleanOptional(address),
		Notes:   cleanOptional(notes),
	}

	if supplier.Email != nil && !emailPattern.MatchString(*supplier.Email) {
		return nil, ErrInvalidEmail
	}

	if supplier.RFC != nil {
		upper := strings.ToUpper(*supplier.RFC)
		if !rfcPattern.MatchString(upper) {
			return nil, ErrInvalidRFC
		}
		supplier.RFC = &upper
	}

	return supplier, nil
}

func cleanOptional(value *string) *string {
	if value == nil {
		return nil
	}

	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}

	return &trimmed
}
