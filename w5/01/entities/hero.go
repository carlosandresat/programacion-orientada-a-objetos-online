package entities

type Hero struct {
	Name string // Exportado (Público)
	hp   int    // No exportado (Privado al paquete 'entities')
}

func NewHero(name string, initialHP int) *Hero {
	return &Hero{Name: name, hp: initialHP}
}

// Getter idiomático: se llama "HP()", NO "GetHP()"
func (h *Hero) HP() int {
	return h.hp
}
