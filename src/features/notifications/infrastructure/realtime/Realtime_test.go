package realtime

import (
	"testing"
	"time"
)

func TestTicketSoloSirveUnaVez(t *testing.T) {
	tickets := NewTickets()
	code, _, err := tickets.Issue("u1")
	if err != nil {
		t.Fatal(err)
	}
	if user, ok := tickets.Redeem(code); !ok || user != "u1" {
		t.Fatalf("primer uso = %q, %v", user, ok)
	}
	if _, ok := tickets.Redeem(code); ok {
		t.Error("el ticket no debe servir dos veces")
	}
	if _, ok := tickets.Redeem("inventado"); ok {
		t.Error("un ticket desconocido no debe servir")
	}
}

func TestTicketVencido(t *testing.T) {
	tickets := NewTickets()
	now := time.Now()
	tickets.now = func() time.Time { return now }
	code, _, _ := tickets.Issue("u1")

	tickets.now = func() time.Time { return now.Add(ticketTTL + time.Second) }
	if _, ok := tickets.Redeem(code); ok {
		t.Error("un ticket vencido no debe servir")
	}
}

func TestHubReparteYDescartaLentos(t *testing.T) {
	hub := NewHub()
	rapido, lento := hub.Register(), hub.Register()

	for i := 0; i < 20; i++ {
		hub.Broadcast([]byte("x"))
		select {
		case <-rapido.Send: // el rápido siempre vacía su cola
		default:
		}
	}

	if hub.Count() != 1 {
		t.Fatalf("conexiones = %d, quiero 1 (el lento se descarta)", hub.Count())
	}
	if _, open := <-lento.Send; !open {
		// vacía lo pendiente hasta ver el cierre
		for range lento.Send {
		}
	}
	hub.Unregister(lento) // no debe fallar si ya se descartó
	hub.Unregister(rapido)
	if hub.Count() != 0 {
		t.Errorf("conexiones = %d, quiero 0", hub.Count())
	}
}
