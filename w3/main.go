package main

import "fmt"

func main() {

	//==================================================
	// ARRAYS
	//==================================================

	fmt.Println("========== ARRAYS ==========")

	// Declaración vacía
	var numeros [5]int
	fmt.Println("Array vacío:", numeros)

	// Declaración con valores
	frutas := [3]string{"Manzana", "Pera", "Uva"}
	fmt.Println("Frutas:", frutas)

	// Acceder por índice
	fmt.Println("Primer elemento:", frutas[0])
	fmt.Println("Segundo elemento:", frutas[1])

	// Modificar elementos
	numeros = [5]int{10, 20, 30, 40, 50}
	numeros[2] = 999
	fmt.Println("Array modificado:", numeros)

	// Longitud
	fmt.Println("Longitud:", len(numeros))

	// Recorrido tradicional
	fmt.Println("\nFor tradicional")

	for i := 0; i < len(numeros); i++ {
		fmt.Println(i, numeros[i])
	}

	// Range
	fmt.Println("\nRange")

	for indice, valor := range numeros {
		fmt.Println(indice, valor)
	}

	// Solo valores
	fmt.Println("\nSolo valores")

	for _, valor := range numeros {
		fmt.Println(valor)
	}

	// Solo índices
	fmt.Println("\nSolo índices")

	for indice := range numeros {
		fmt.Println(indice)
	}

	//--------------------------------------------------
	// Los arrays se copian completamente
	//--------------------------------------------------

	fmt.Println("\nCopia de arrays")

	a := [3]int{1, 2, 3}
	b := a

	b[0] = 100

	fmt.Println("Original:", a)
	fmt.Println("Copia:", b)

	//--------------------------------------------------
	// Comparación de arrays
	//--------------------------------------------------

	fmt.Println("\nComparación")

	x := [3]int{1, 2, 3}
	y := [3]int{1, 2, 3}

	fmt.Println(x == y)

	//--------------------------------------------------
	// Array multidimensional
	//--------------------------------------------------

	fmt.Println("\nMatriz")

	var matriz [2][3]int

	matriz[0][0] = 10
	matriz[1][2] = 50

	fmt.Println(matriz)

	//--------------------------------------------------
	// El compilador calcula automáticamente el tamaño
	//--------------------------------------------------

	fmt.Println("\nTamaño automático")

	auto := [...]int{1, 2, 3, 4, 5}
	fmt.Println(auto)

	//--------------------------------------------------
	// Array muy grande
	//--------------------------------------------------

	var gigante [100000]int
	fmt.Println("Primer elemento del array gigante:", gigante[0])

	//--------------------------------------------------
	// ERRORES (descomentar)
	//--------------------------------------------------

	// fmt.Println(numeros[10]) // panic: index out of range

	// var c [3]int
	// var d [4]int
	// c = d // tipos diferentes

	//==================================================
	// SLICES
	//==================================================

	fmt.Println("\n\n========== SLICES ==========")

	//--------------------------------------------------
	// Declaración
	//--------------------------------------------------

	var slice []int
	fmt.Println(slice)

	//--------------------------------------------------
	// Slice con valores
	//--------------------------------------------------

	slice = []int{10, 20, 30}

	fmt.Println(slice)

	fmt.Println("len:", len(slice))
	fmt.Println("cap:", cap(slice))

	//--------------------------------------------------
	// append
	//--------------------------------------------------

	slice = append(slice, 40)

	fmt.Println(slice)

	slice = append(slice, 50, 60, 70)

	fmt.Println(slice)

	//--------------------------------------------------
	// make
	//--------------------------------------------------

	fmt.Println("\nmake")

	s1 := make([]int, 5)

	fmt.Println(s1)

	s2 := make([]int, 5, 10)

	fmt.Println("len:", len(s2))
	fmt.Println("cap:", cap(s2))

	//--------------------------------------------------
	// Sub slices
	//--------------------------------------------------

	dias := []string{
		"Lunes",
		"Martes",
		"Miércoles",
		"Jueves",
		"Viernes",
	}

	fmt.Println(dias[:3])
	fmt.Println(dias[2:])
	fmt.Println(dias[:])

	//--------------------------------------------------
	// Comparten memoria
	//--------------------------------------------------

	fmt.Println("\nComparten memoria")

	origen := []int{1, 2, 3, 4}

	sub := origen[1:3]

	sub[0] = 999

	fmt.Println(origen)
	fmt.Println(sub)

	//--------------------------------------------------
	// Copiar slices
	//--------------------------------------------------

	fmt.Println("\nCopy")

	original := []int{1, 2, 3}

	copia := make([]int, len(original))

	copy(copia, original)

	copia[0] = 100

	fmt.Println(original)
	fmt.Println(copia)

	//--------------------------------------------------
	// Eliminar un elemento
	//--------------------------------------------------

	fmt.Println("\nEliminar elemento")

	valores := []int{10, 20, 30, 40}

	valores = append(valores[:2], valores[3:]...)

	fmt.Println(valores)

	//--------------------------------------------------
	// Insertar elemento
	//--------------------------------------------------

	fmt.Println("\nInsertar elemento")

	lista := []int{1, 2, 4, 5}

	pos := 2
	valor := 3

	lista = append(lista[:pos],
		append([]int{valor}, lista[pos:]...)...)

	fmt.Println(lista)

	//--------------------------------------------------
	// Range
	//--------------------------------------------------

	fmt.Println("\nRange")

	for i, v := range lista {
		fmt.Println(i, v)
	}

	//--------------------------------------------------
	// Crecimiento automático
	//--------------------------------------------------

	fmt.Println("\nCrecimiento automático")

	dinamico := []int{}

	fmt.Println("Inicial:", len(dinamico), cap(dinamico))

	for i := 0; i < 20; i++ {
		dinamico = append(dinamico, i)

		fmt.Println(
			"Elemento:", i,
			"len:", len(dinamico),
			"cap:", cap(dinamico),
		)
	}

	//==================================================
	// MAPS
	//==================================================

	fmt.Println("\n\n========== MAPS ==========")

	//--------------------------------------------------
	// make
	//--------------------------------------------------

	edades := make(map[string]int)

	fmt.Println(edades)

	//--------------------------------------------------
	// Agregar
	//--------------------------------------------------

	edades["Carlos"] = 25
	edades["Ana"] = 20
	edades["Juan"] = 30

	fmt.Println(edades)

	//--------------------------------------------------
	// Acceder
	//--------------------------------------------------

	fmt.Println(edades["Carlos"])

	//--------------------------------------------------
	// Modificar
	//--------------------------------------------------

	edades["Juan"] = 31

	fmt.Println(edades)

	//--------------------------------------------------
	// Eliminar
	//--------------------------------------------------

	delete(edades, "Ana")

	fmt.Println(edades)

	//--------------------------------------------------
	// Buscar una clave
	//--------------------------------------------------

	edad, existe := edades["Pedro"]

	fmt.Println("Edad:", edad)
	fmt.Println("Existe:", existe)

	edad, existe = edades["Carlos"]

	fmt.Println("Edad:", edad)
	fmt.Println("Existe:", existe)

	//--------------------------------------------------
	// Recorrer map
	//--------------------------------------------------

	fmt.Println("\nMap completo")

	for nombre, edad := range edades {
		fmt.Println(nombre, edad)
	}

	//--------------------------------------------------
	// Solo claves
	//--------------------------------------------------

	fmt.Println("\nSolo claves")

	for nombre := range edades {
		fmt.Println(nombre)
	}

	//--------------------------------------------------
	// Solo valores
	//--------------------------------------------------

	fmt.Println("\nSolo valores")

	for _, edad := range edades {
		fmt.Println(edad)
	}

	//--------------------------------------------------
	// Map dentro de map
	//--------------------------------------------------

	fmt.Println("\nMap anidado")

	alumnos := map[string]map[string]int{
		"Ana": {
			"Programación": 95,
			"Matemáticas":  90,
		},
	}

	fmt.Println(alumnos)

	//--------------------------------------------------
	// Slice de maps
	//--------------------------------------------------

	fmt.Println("\nSlice de Maps")

	personas := []map[string]string{
		{
			"nombre": "Carlos",
			"ciudad": "Quito",
		},
		{
			"nombre": "Ana",
			"ciudad": "Cuenca",
		},
	}

	fmt.Println(personas)

	//--------------------------------------------------
	// Contador de palabras
	//--------------------------------------------------

	fmt.Println("\nContador")

	palabras := []string{
		"go",
		"python",
		"go",
		"java",
		"go",
	}

	contador := make(map[string]int)

	for _, palabra := range palabras {
		contador[palabra]++
	}

	fmt.Println(contador)

	//--------------------------------------------------
	// Leer una clave inexistente
	//--------------------------------------------------

	fmt.Println("\nClave inexistente")

	fmt.Println(edades["XYZ"])

	//--------------------------------------------------
	// ERRORES (descomentar)
	//--------------------------------------------------

	// var mapa map[string]int
	// mapa["Carlos"] = 25 // panic

	// a := map[string]int{}
	// b := map[string]int{}
	// fmt.Println(a == b) // no permitido

	//==================================================
	// FIN
	//==================================================
}
