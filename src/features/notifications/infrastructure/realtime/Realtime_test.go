package realtime

import (
	"context"
	"sync"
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

func TestSweepSoloRevisaConConexiones(t *testing.T) {
	var mu sync.Mutex
	calls := 0
	connected := false
	push := func(context.Context) error { mu.Lock(); calls++; mu.Unlock(); return nil }
	hasClients := func() bool { mu.Lock(); defer mu.Unlock(); return connected }

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { Sweep(ctx, 5*time.Millisecond, hasClients, push); close(done) }()

	time.Sleep(40 * time.Millisecond)
	mu.Lock()
	if calls != 0 {
		t.Errorf("sin conexiones no debe revisar; revisó %d veces", calls)
	}
	connected = true
	mu.Unlock()

	time.Sleep(40 * time.Millisecond)
	mu.Lock()
	if calls == 0 {
		t.Error("con conexiones debe revisar")
	}
	mu.Unlock()

	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Sweep no terminó al cancelar el contexto")
	}
}
