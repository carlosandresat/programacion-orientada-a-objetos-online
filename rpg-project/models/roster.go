package models

import "errors"

// ==================================================
// ROSTER (Bloque 3 — Roster, Party y Orden por Velocidad)
// ==================================================
// Roster es la colección completa de personajes creados por el jugador: crear, listar,
// borrar y seleccionar. No todo Character del roster participa en el juego al mismo
// tiempo — solo hasta 4 de ellos forman el Party activo (ver party.go). Se diseña
// pensando en que en Semana 8 esto sea una cuenta serializada a JSON: solo guarda datos
// de los personajes, sin ningún estado de interfaz (menús, cursores, etc.).
type Roster struct {
	characters []*Character
}

// NewRoster crea un roster vacío.
func NewRoster() *Roster {
	return &Roster{characters: make([]*Character, 0)}
}

// Add incorpora un personaje recién creado al roster.
func (r *Roster) Add(c *Character) {
	r.characters = append(r.characters, c)
}

// Characters devuelve todos los personajes del roster, estén o no en el party activo.
func (r *Roster) Characters() []*Character {
	return r.characters
}

// Count devuelve cuántos personajes tiene el roster.
func (r *Roster) Count() int { return len(r.characters) }

// Get selecciona un personaje del roster por índice (Manejo de Errores - Semana 5).
func (r *Roster) Get(index int) (*Character, error) {
	if index < 0 || index >= len(r.characters) {
		return nil, errors.New("índice de roster fuera de rango")
	}
	return r.characters[index], nil
}

// Remove borra un personaje del roster de forma permanente. No lo saca del party activo
// por su cuenta — quien llame a Remove es responsable de desvincularlo también del party
// si estaba en él (ver Party.RemoveCharacter), porque Roster no conoce a Party.
func (r *Roster) Remove(index int) (*Character, error) {
	if index < 0 || index >= len(r.characters) {
		return nil, errors.New("índice de roster fuera de rango")
	}
	removed := r.characters[index]
	r.characters = append(r.characters[:index], r.characters[index+1:]...)
	return removed, nil
}
