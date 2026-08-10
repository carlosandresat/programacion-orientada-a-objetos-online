package game

import (
	"fmt"
	"rpg-project/models"
)

// PromptTalentChoice muestra el menú de selección de talento cuando el jugador
// tiene un punto pendiente (otorgado al subir de nivel — ver Character.levelUp).
// Las 3 opciones se generan al azar por models.RollTalentOptions, ya filtradas por la
// clase del personaje (Bloque 7): normalmente de tier Base con una chance baja de salir
// en Plus/Extra Plus, salvo en niveles múltiplos de 5 (las 3 en Plus) o de 10 (las 3 en
// Extra Plus).
func PromptTalentChoice(player *models.Character) {
	options := models.RollTalentOptions(player.Level(), player.Class())

	fmt.Println("\n=======================================================")
	fmt.Println("🌟 ¡NUEVO TALENTO DISPONIBLE! Elige una mejora permanente:")
	fmt.Println("=======================================================")
	for idx, option := range options {
		fmt.Printf(" %d. %s\n", idx+1, option.Description)
	}
	fmt.Print("Selecciona un talento: ")

	var choice int
	_, err := fmt.Scan(&choice)
	if err != nil || choice < 1 || choice > len(options) {
		choice = 1 // Por defecto la primera opción si ingresa algo inválido
	}

	chosen := options[choice-1]
	if err := player.ApplyTalent(chosen); err != nil {
		fmt.Println("❌", err)
		return
	}
	fmt.Printf("✨ ¡Obtuviste el talento [%s]!\n", chosen.Name)
}
