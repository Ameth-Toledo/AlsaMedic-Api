package entities

type Count struct {
	Label string
	Count int
}

// Report es lo que se le muestra a la persona: qué se migró, qué se limpió y qué debe revisar.
type Report struct {
	Counts   []Count
	Cleanups []Count
	Warnings []string
}
