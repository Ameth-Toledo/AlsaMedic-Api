package usecases

import (
	"regexp"
	"strings"

	"AlsaMedic-Api/src/features/clients/domain/entities"
)

var (
	emailPattern = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
	rfcPattern   = regexp.MustCompile(`^[A-ZÑ&]{3,4}[0-9]{6}[A-Z0-9]{3}$`)
)

// buildClient aplica las reglas de negocio de un cliente: texto recortado,
// vacío como ausente, RFC en mayúsculas, y nombre, correo y RFC válidos.
func buildClient(name string, contact, phone, email, rfc, address, notes *string) (*entities.Client, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, ErrNameRequired
	}

	client := &entities.Client{
		Name:    name,
		Contact: cleanOptional(contact),
		Phone:   cleanOptional(phone),
		Email:   cleanOptional(email),
		RFC:     cleanOptional(rfc),
		Address: cleanOptional(address),
		Notes:   cleanOptional(notes),
	}

	if client.Email != nil && !emailPattern.MatchString(*client.Email) {
		return nil, ErrInvalidEmail
	}

	if client.RFC != nil {
		upper := strings.ToUpper(*client.RFC)
		if !rfcPattern.MatchString(upper) {
			return nil, ErrInvalidRFC
		}
		client.RFC = &upper
	}

	return client, nil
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
