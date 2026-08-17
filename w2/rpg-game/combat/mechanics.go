package combat

import "fmt"

// Los campos y funciones en mayúscula están EXPORTADOS (Públicos)
type Enemy struct {
	Name string
	HP   int
}

func PerformAction() {
	fmt.Println("Paquete de combate inicializado.")
}

// Se ejecuta automáticamente UNA VEZ cuando el paquete se carga
func init() {
	fmt.Println("[Sistema] Base de datos de combate cargada exitosamente.")
}
