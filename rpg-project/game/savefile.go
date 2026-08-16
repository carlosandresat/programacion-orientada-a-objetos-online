package game

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"rpg-project/models"
)

// ==================================================
// GUARDAR Y CARGAR PARTIDA (SERIALIZACIÓN EJEMPLO — adelanto de Semana 8)
// ==================================================
// Esta es la mitad "de archivo y de interfaz" del sistema de guardado: el mapeo de datos
// (los DTOs y sus conversiones) vive en models/savegame.go, siguiendo la misma división que
// el resto del proyecto -- models posee los datos, game posee la interacción con el
// jugador. Aquí solo se decide DÓNDE se guarda (3 ranuras en el disco) y CÓMO se le muestra
// eso al jugador.

// defaultSaveDir es la carpeta de guardado cuando nadie configura otra: relativa al
// directorio desde el que se ejecuta el juego, que es lo natural al jugar en consola.
const defaultSaveDir = "saves"

// saveDirEnv es la variable de entorno que sobrescribe esa carpeta (Bloque H, Semana 8). Hace
// falta porque dentro de un contenedor el directorio de trabajo no es el del código fuente, y
// porque en un servidor puede convenir apuntar el guardado a un volumen montado aparte. Se
// resuelve una sola vez al arrancar: cambiar la variable con el programa ya corriendo no tiene
// efecto, que es justo lo que se quiere de una opción de despliegue.
const saveDirEnv = "GOQUEST_SAVE_DIR"

var saveDir = resolveSaveDir()

func resolveSaveDir() string {
	if dir := os.Getenv(saveDirEnv); dir != "" {
		return dir
	}
	return defaultSaveDir
}

// SaveDir expone la carpeta de guardado en uso para que otros paquetes (cmd/seed al escribir
// el pool, web al leerlo) no tengan que repetir la constante ni volver a leer el entorno.
func SaveDir() string {
	return saveDir
}

// SaveSlotCount es cuántas partidas guardadas puede tener el jugador a la vez.
const SaveSlotCount = 3

func slotPath(slot int) string {
	return filepath.Join(saveDir, fmt.Sprintf("slot%d.json", slot))
}

func slotExists(slot int) bool {
	_, err := os.Stat(slotPath(slot))
	return err == nil
}

// SaveToSlot serializa el roster completo y el party activo a la ranura indicada (1..SaveSlotCount).
func SaveToSlot(roster *models.Roster, party *models.Party, slot int) error {
	if slot < 1 || slot > SaveSlotCount {
		return fmt.Errorf("ranura de guardado inválida: %d", slot)
	}

	if err := os.MkdirAll(saveDir, 0755); err != nil {
		return fmt.Errorf("no se pudo crear la carpeta de guardado: %w", err)
	}

	save := models.ToSaveGame(roster, party)

	// SERIALIZACIÓN EJEMPLO: MarshalIndent en vez de Marshal a propósito -- para esta clase
	// conviene que el archivo .json quede legible al abrirlo, no compacto en una sola línea.
	raw, err := json.MarshalIndent(save, "", "  ")
	if err != nil {
		return fmt.Errorf("no se pudo convertir la partida a JSON: %w", err)
	}

	if err := os.WriteFile(slotPath(slot), raw, 0644); err != nil {
		return fmt.Errorf("no se pudo escribir el archivo de guardado: %w", err)
	}
	return nil
}

// LoadFromSlot lee y deserializa la ranura indicada, reconstruyendo el roster y el party
// activo tal como quedaron guardados.
func LoadFromSlot(slot int) (*models.Roster, *models.Party, error) {
	if slot < 1 || slot > SaveSlotCount {
		return nil, nil, fmt.Errorf("ranura de guardado inválida: %d", slot)
	}

	raw, err := os.ReadFile(slotPath(slot))
	if err != nil {
		return nil, nil, fmt.Errorf("no se pudo leer el archivo de guardado: %w", err)
	}

	var save models.SaveGame
	if err := json.Unmarshal(raw, &save); err != nil {
		return nil, nil, fmt.Errorf("el archivo de guardado está corrupto o no es un JSON válido: %w", err)
	}

	return models.FromSaveGame(save)
}

// SlotSummaries devuelve una línea legible por cada una de las SaveSlotCount ranuras --
// "(vacía)" si no existe ningún archivo, o un resumen de la partida si sí.
func SlotSummaries() []string {
	summaries := make([]string, SaveSlotCount)
	for i := range summaries {
		slot := i + 1
		if !slotExists(slot) {
			summaries[i] = "(vacía)"
			continue
		}

		raw, err := os.ReadFile(slotPath(slot))
		if err != nil {
			summaries[i] = "(no se pudo leer)"
			continue
		}

		var save models.SaveGame
		if err := json.Unmarshal(raw, &save); err != nil {
			summaries[i] = "(archivo corrupto)"
			continue
		}

		summaries[i] = save.Summary()
	}
	return summaries
}

// printSlotList imprime las SaveSlotCount ranuras numeradas, reutilizado por los dos menús.
func printSlotList(summaries []string) {
	for i, summary := range summaries {
		fmt.Printf(" [%d] %s\n", i+1, summary)
	}
	fmt.Println(" [0] Cancelar")
}

// ShowSaveMenu pregunta en qué ranura guardar y confirma antes de sobrescribir una ya
// ocupada, para no perder una partida guardada por accidente.
func ShowSaveMenu(roster *models.Roster, party *models.Party) {
	fmt.Println("\n=============================================")
	fmt.Println("💾 GUARDAR PARTIDA")
	fmt.Println("=============================================")
	summaries := SlotSummaries()
	printSlotList(summaries)
	fmt.Println("---------------------------------------------")
	fmt.Print("Elige una ranura para guardar: ")

	var choice int
	_, err := fmt.Scan(&choice)
	if err != nil || choice == 0 {
		return
	}
	if choice < 1 || choice > SaveSlotCount {
		fmt.Println("❌ Ranura inválida.")
		return
	}

	if summaries[choice-1] != "(vacía)" {
		fmt.Printf("⚠️  La ranura %d ya tiene una partida (%s).\n", choice, summaries[choice-1])
		fmt.Print("¿Sobrescribirla? [s/n]: ")
		var confirm string
		fmt.Scan(&confirm)
		if confirm != "s" && confirm != "S" {
			fmt.Println("Guardado cancelado.")
			return
		}
	}

	if err := SaveToSlot(roster, party, choice); err != nil {
		fmt.Println("❌ Error al guardar:", err)
		return
	}
	fmt.Printf("✅ Partida guardada en la ranura %d.\n", choice)
}

// ShowLoadMenu pregunta qué ranura cargar. Si el jugador elige una con partida válida,
// retorna el roster y el party reconstruidos con ok=true; en cualquier otro caso (cancela,
// ranura vacía, archivo corrupto) retorna ok=false y ya dejó impreso el motivo.
func ShowLoadMenu() (roster *models.Roster, party *models.Party, ok bool) {
	fmt.Println("\n=============================================")
	fmt.Println("📂 CARGAR PARTIDA")
	fmt.Println("=============================================")
	summaries := SlotSummaries()
	printSlotList(summaries)
	fmt.Println("---------------------------------------------")
	fmt.Print("Elige una ranura para cargar: ")

	var choice int
	_, err := fmt.Scan(&choice)
	if err != nil || choice == 0 {
		return nil, nil, false
	}
	if choice < 1 || choice > SaveSlotCount || summaries[choice-1] == "(vacía)" {
		fmt.Println("❌ Esa ranura no tiene una partida guardada.")
		return nil, nil, false
	}

	loadedRoster, loadedParty, err := LoadFromSlot(choice)
	if err != nil {
		fmt.Println("❌ Error al cargar:", err)
		return nil, nil, false
	}

	fmt.Printf("✅ Partida de la ranura %d cargada.\n", choice)
	return loadedRoster, loadedParty, true
}
