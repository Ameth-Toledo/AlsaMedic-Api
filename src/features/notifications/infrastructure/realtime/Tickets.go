package realtime

import (
	"crypto/rand"
	"encoding/base64"
	"sync"
	"time"
)

const ticketTTL = 30 * time.Second

// Tickets son códigos de un solo uso para abrir el websocket. El navegador no envía la cookie de
// sesión al conectarse directo a otro sitio, así que se pide un ticket por la ruta autenticada.
type Tickets struct {
	mu      sync.Mutex
	pending map[string]ticket
	now     func() time.Time
}

type ticket struct {
	userID  string
	expires time.Time
}

func NewTickets() *Tickets { return &Tickets{pending: map[string]ticket{}, now: time.Now} }

func (t *Tickets) Issue(userID string) (string, time.Time, error) {
	raw := make([]byte, 24)
	if _, err := rand.Read(raw); err != nil {
		return "", time.Time{}, err
	}
	code := base64.RawURLEncoding.EncodeToString(raw)

	t.mu.Lock()
	defer t.mu.Unlock()

	now := t.now()
	for key, value := range t.pending {
		if now.After(value.expires) {
			delete(t.pending, key)
		}
	}
	expires := now.Add(ticketTTL)
	t.pending[code] = ticket{userID: userID, expires: expires}

	return code, expires, nil
}

// Redeem consume el ticket: sirve una sola vez y solo antes de expirar.
func (t *Tickets) Redeem(code string) (string, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()

	value, ok := t.pending[code]
	delete(t.pending, code)
	if !ok || t.now().After(value.expires) {
		return "", false
	}

	return value.userID, true
}
