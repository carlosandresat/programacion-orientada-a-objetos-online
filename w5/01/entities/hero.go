package entities

type Hero struct {
	Name string // Exported (Public)
	hp   int    // Unexported (Private to package 'entities')
}

func NewHero(name string, initialHP int) *Hero {
	return &Hero{Name: name, hp: initialHP}
}

// Idiomatic Getter: Named "HP()", NOT "GetHP()"
func (h *Hero) HP() int {
	return h.hp
}
