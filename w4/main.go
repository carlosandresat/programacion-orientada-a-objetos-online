package main

import "fmt"

//==================================================
// STRUCTS
//==================================================

type Estudiante struct {
	Nombre   string
	Edad     int
	Promedio float64
}

//==================================================
// STRUCT ANIDADO
//==================================================

type Direccion struct {
	Ciudad string
	Pais   string
}

type Persona struct {
	Nombre    string
	Direccion Direccion
}

//==================================================
// MÉTODOS
//==================================================

// Receptor por valor
func (e Estudiante) Presentarse() {
	fmt.Println("Hola, soy", e.Nombre)
}

// Receptor por valor
func (e Estudiante) EsMayorEdad() bool {
	return e.Edad >= 18
}

// Receptor por puntero
func (e *Estudiante) CumplirAnios() {
	e.Edad++
}

// Receptor por puntero
func (e *Estudiante) CambiarPromedio(nuevo float64) {
	e.Promedio = nuevo
}

//==================================================
// FUNCIONES
//==================================================

func Saludar(nombre string) {
	fmt.Println("Bienvenido", nombre)
}

func CalcularPromedio(a, b float64) float64 {
	return (a + b) / 2
}

//==================================================
// CONSTRUCTORES
//==================================================

func NuevoEstudiante(nombre string, edad int, promedio float64) Estudiante {

	return Estudiante{
		Nombre:   nombre,
		Edad:     edad,
		Promedio: promedio,
	}

}

func NuevoEstudiantePuntero(nombre string, edad int) *Estudiante {

	return &Estudiante{
		Nombre: nombre,
		Edad:   edad,
	}

}

//==================================================
// MAIN
//==================================================

func main() {

	fmt.Println("========== STRUCTS ==========")

	//--------------------------------------------------
	// Declarar un objeto vacío
	//--------------------------------------------------

	var e1 Estudiante

	fmt.Println(e1)

	//--------------------------------------------------
	// Asignar atributos
	//--------------------------------------------------

	e1.Nombre = "Carlos"
	e1.Edad = 24
	e1.Promedio = 9.5

	fmt.Println(e1)

	//--------------------------------------------------
	// Crear objeto con valores
	//--------------------------------------------------

	e2 := Estudiante{
		Nombre:   "Ana",
		Edad:     20,
		Promedio: 8.8,
	}

	fmt.Println(e2)

	//--------------------------------------------------
	// Acceder a atributos
	//--------------------------------------------------

	fmt.Println(e2.Nombre)
	fmt.Println(e2.Edad)
	fmt.Println(e2.Promedio)

	//--------------------------------------------------
	// Modificar atributos
	//--------------------------------------------------

	e2.Promedio = 9.8

	fmt.Println(e2)

	//--------------------------------------------------
	// Struct anónimo
	//--------------------------------------------------

	fmt.Println("\nStruct Anónimo")

	profesor := struct {
		Nombre  string
		Materia string
	}{
		Nombre:  "Luis",
		Materia: "Programación",
	}

	fmt.Println(profesor)

	//--------------------------------------------------
	// Struct anidado
	//--------------------------------------------------

	fmt.Println("\nStruct Anidado")

	p := Persona{
		Nombre: "Pedro",
		Direccion: Direccion{
			Ciudad: "Quito",
			Pais:   "Ecuador",
		},
	}

	fmt.Println(p)

	fmt.Println(p.Direccion.Ciudad)

	//--------------------------------------------------
	// Copia de structs
	//--------------------------------------------------

	fmt.Println("\nCopia")

	a := Estudiante{
		Nombre: "Juan",
		Edad:   18,
	}

	b := a

	b.Nombre = "María"

	fmt.Println(a)
	fmt.Println(b)

	//--------------------------------------------------
	// Comparación
	//--------------------------------------------------

	fmt.Println("\nComparación")

	x := Estudiante{"Carlos", 20, 9}
	y := Estudiante{"Carlos", 20, 9}

	fmt.Println(x == y)

	//==================================================
	// MÉTODOS
	//==================================================

	fmt.Println("\n========== MÉTODOS ==========")

	e2.Presentarse()

	fmt.Println(e2.EsMayorEdad())

	fmt.Println("\nCumplir años")

	fmt.Println(e2.Edad)

	e2.CumplirAnios()

	fmt.Println(e2.Edad)

	fmt.Println("\nCambiar promedio")

	fmt.Println(e2.Promedio)

	e2.CambiarPromedio(10)

	fmt.Println(e2.Promedio)

	//==================================================
	// FUNCIONES
	//==================================================

	fmt.Println("\n========== FUNCIONES ==========")

	Saludar("Carlos")

	promedio := CalcularPromedio(8, 10)

	fmt.Println(promedio)

	//==================================================
	// CONSTRUCTORES
	//==================================================

	fmt.Println("\n========== CONSTRUCTORES ==========")

	nuevo := NuevoEstudiante(
		"Sofía",
		21,
		9.2,
	)

	fmt.Println(nuevo)

	fmt.Println("\nConstructor con puntero")

	nuevo2 := NuevoEstudiantePuntero(
		"David",
		19,
	)

	fmt.Println(nuevo2)

	fmt.Println(*nuevo2)

	//==================================================
	// CASOS CURIOSOS
	//==================================================

	fmt.Println("\n========== CASOS CURIOSOS ==========")

	//--------------------------------------------------
	// Struct sin nombres de campos
	//--------------------------------------------------

	s1 := Estudiante{"Mario", 22, 8.5}

	fmt.Println(s1)

	//--------------------------------------------------
	// Solo algunos campos
	//--------------------------------------------------

	s2 := Estudiante{
		Nombre: "Julia",
	}

	fmt.Println(s2)

	//--------------------------------------------------
	// Slice de structs
	//--------------------------------------------------

	fmt.Println("\nSlice de Structs")

	estudiantes := []Estudiante{
		{"Ana", 20, 9},
		{"Luis", 19, 8},
		{"Pedro", 21, 10},
	}

	for _, e := range estudiantes {
		fmt.Println(e)
	}

	//--------------------------------------------------
	// Map de structs
	//--------------------------------------------------

	fmt.Println("\nMap de Structs")

	mapa := map[string]Estudiante{
		"100": {
			Nombre:   "Carlos",
			Edad:     24,
			Promedio: 10,
		},
		"101": {
			Nombre:   "Ana",
			Edad:     20,
			Promedio: 9,
		},
	}

	fmt.Println(mapa)

	//--------------------------------------------------
	// Punteros a structs
	//--------------------------------------------------

	fmt.Println("\nPunteros")

	pe := &Estudiante{
		Nombre: "José",
		Edad:   18,
	}

	fmt.Println(pe)

	fmt.Println(pe.Nombre)

	pe.CumplirAnios()

	fmt.Println(pe)

	//--------------------------------------------------
	// Struct dentro de un slice
	//--------------------------------------------------

	fmt.Println("\nAgregar al slice")

	estudiantes = append(estudiantes,
		Estudiante{
			Nombre:   "Laura",
			Edad:     23,
			Promedio: 9.7,
		},
	)

	fmt.Println(estudiantes)

	//--------------------------------------------------
	// Función anónima usando structs
	//--------------------------------------------------

	fmt.Println("\nFunción Anónima")

	imprimir := func(e Estudiante) {
		fmt.Println(e.Nombre)
	}

	imprimir(e1)

	//--------------------------------------------------
	// Zero Value
	//--------------------------------------------------

	fmt.Println("\nZero Value")

	var vacio Estudiante

	fmt.Println(vacio)

	//--------------------------------------------------
	// new()
	//--------------------------------------------------

	fmt.Println("\nnew()")

	obj := new(Estudiante)

	obj.Nombre = "Miguel"

	fmt.Println(obj)
	fmt.Println(*obj)

}
