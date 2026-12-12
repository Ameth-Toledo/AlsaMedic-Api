package legacy

import "AlsaMedic-Api/src/features/migrations/domain/entities"

// Log recoge lo que la limpieza corrigió, lo que hay que revisar y lo que impide migrar.
type Log struct {
	fixes    map[string]int
	order    []string
	warnings []string
	seen     map[string]bool
	blockers []string
}

func NewLog() *Log {
	return &Log{fixes: map[string]int{}, seen: map[string]bool{}}
}

// Fixed anota una corrección automática; se cuentan por regla.
func (l *Log) Fixed(rule string) {
	if _, ok := l.fixes[rule]; !ok {
		l.order = append(l.order, rule)
	}
	l.fixes[rule]++
}

// Warn anota algo que la persona debe revisar (sin repetir).
func (l *Log) Warn(message string) {
	if !l.seen[message] {
		l.seen[message] = true
		l.warnings = append(l.warnings, message)
	}
}

// Block anota un problema que impide migrar: el resultado dejaría de coincidir con el respaldo.
func (l *Log) Block(message string) {
	l.blockers = append(l.blockers, message)
}

func (l *Log) Cleanups() []entities.Count {
	counts := make([]entities.Count, 0, len(l.order))
	for _, rule := range l.order {
		counts = append(counts, entities.Count{Label: rule, Count: l.fixes[rule]})
	}

	return counts
}

func (l *Log) Warnings() []string { return l.warnings }

func (l *Log) Blockers() []string { return l.blockers }
