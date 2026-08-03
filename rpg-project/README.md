# ⚔️ GoQuest — Juego RPG por Consola en Go

**GoQuest** es un juego de rol (RPG) por consola interactivo desarrollado en el lenguaje **Go (Golang)**. Está diseñado como un proyecto integrador para el curso universitario de **Programación Orientada a Objetos (POO)**, sirviendo como demostración práctica de los conceptos vistos desde la **Semana 1 hasta la Semana 5**.

---

## 📋 Tabla de Contenidos
- [🎯 Objetivo Pedagógico](#-objetivo-pedagógico)
- [🎮 Guía del Juego](#-guía-del-juego)
  - [Creación de Personaje](#creación-de-personaje)
  - [Mecánica de Combate (6 Acciones)](#mecánica-de-combate-6-acciones)
  - [🔮 Sistema Elemental](#-sistema-elemental)
  - [🗡️ Efectos Especiales de Armas](#️-efectos-especiales-de-armas)
  - [🎒 Inventario y 🏪 Tienda](#-inventario-y--tienda)
- [🛠️ Cómo Ejecutar el Proyecto](#️-cómo-ejecutar-el-proyecto)
- [📂 Arquitectura del Proyecto](#-arquitectura-del-proyecto)
- [🎓 Mapeo de Conceptos por Semana (S1 - S5)](#-mapeo-de-conceptos-por-semana-s1---s5)
- [🔮 Notas para la Semana 6: Interfaces y Polimorfismo](#-notas-para-la-semana-6-interfaces-y-polimorfismo)

---

## 🎯 Objetivo Pedagógico

El código de **GoQuest** está estructurado intencionalmente para mostrar cómo se aplican los patrones de diseño y las características idiomáticas de Go en un proyecto real:
- **Código (identificadores, structs, funciones)** en **Inglés** siguiendo estándares de la industria.
- **Comentarios y Mensajes de Consola** en **Español** para facilitar la comprensión docente y del estudiante.

---

## 🎮 Guía del Juego

### Creación de Personaje
Al iniciar, el jugador ingresa su nombre y elige una de las 3 clases iniciales:
1. 🛡️ **Warrior (Guerrero)**: Alta salud y defensa. Empieza con Espada de Hierro y el hechizo *Grito de Guerra*.
2. 🔮 **Mage (Mago)**: Alto maná y poder mágico. Empieza con Varita Arcana (+Bonus Mágico) y los hechizos *Bola de Fuego* y *Ráfaga de Hielo*.
3. 🗡️ **Rogue (Pícaro)**: Rápido y versátil. Empieza con Dagas Gemelas (efecto Drenar Maná) y el hechizo *Golpe Sombrío*.

### Mecánica de Combate (6 Acciones)
Los combates son por turnos. En tu turno puedes elegir:
1. ⚔️ **Atacar con Arma**: Daño físico basado en tu ataque efectivo, elemento del arma y efectos especiales.
2. 🔮 **Lanzar Hechizo**: Consume MP para lanzar hechizos de daño elemental, curación o buffs.
3. 🧪 **Usar Consumible**: Restaura Vida/Maná con ítems de la mochila.
4. 🗡️ **Cambiar Arma Equipada**: Intercambia de arma en pleno combate para aprovechar las debilidades enemigas.
5. 🛡️ **Cambiar Armadura Equipada**: Adapta tu defensa según el tipo de daño enemigo.
6. 🏃 **Huir**: 40% de probabilidad de escapar sin sufrir más daño.

---

### 🔮 Sistema Elemental

Existen **5 Elementos**: `Fire`, `Water`, `Earth`, `Wind` y `Dark`.

```
                  Ataque →
Defensor ↓    Fire    Water   Earth   Wind    Dark
─────────────────────────────────────────────────────
Fire          1.0     2.0     0.5     1.0     1.0
Water         0.5     1.0     1.0     2.0     1.0
Earth         2.0     1.0     1.0     0.5     1.0
Wind          1.0     0.5     2.0     1.0     1.0
Dark          1.0     1.0     1.0     1.0     0.0  ← Inmunidad
```

- **💥 Daño x2.0 (Súper Efectivo)**: Atacar con el elemento débil del enemigo.
- **🛡️ Daño x0.5 (Resistencia)**: Atacar a un elemento resistente.
- **⛔ Daño x0.0 (Inmunidad)**: Ataques de `Dark` contra enemigos de `Dark` no causan daño.

---

### 🗡️ Efectos Especiales de Armas

| Efecto | Descripción | Ejemplo de Arma |
|--------|-------------|-----------------|
| `BoostMagic` | Aumenta el poder de los hechizos lanzados. | Báculo Arcano (+15 Poder Mágico) |
| `DebuffDefense` | Reduce la defensa del enemigo en cada golpe. | Daga Ácida (-3 DEF Enemiga) |
| `DebuffAttack` | Reduce el ataque enemigo al impactar. | Martillo de Escarcha (-4 ATK Enemigo) |
| `Lifesteal` | Roba vida al enemigo proporcional al daño infligido. | Hoja Sangrienta (20% Robavida) |
| `DrainMP` | Restaura Maná al héroe en cada ataque. | Arco Tormenta (+5 MP) |

---

### 🎒 Inventario y 🏪 Tienda

- **Mochila**: Puedes guardar armas, armaduras y pociones. Los ítems pueden equiparse, usarse o descartarse.
- **Tienda**: Permite comprar nuevas armas elementales, armaduras y pociones usando el oro obtenido en combates, así como vender ítems no deseados por el 50% de su valor.

---

## 🛠️ Cómo Ejecutar el Proyecto

Requisitos: **Go 1.22+** instalado.

1. Abre la terminal en el directorio del proyecto:
   ```bash
   cd "rpg-project"
   ```

2. Ejecuta el juego directamente:
   ```bash
   go run main.go
   ```

3. O compila el ejecutable:
   ```bash
   go build -o rpg.exe main.go
   ./rpg.exe
   ```

---

## 📂 Arquitectura del Proyecto

```
rpg-project/
├── go.mod               # Módulo Go
├── README.md            # Guía completa del proyecto
├── main.go              # Punto de entrada, creación de personaje y Game Loop
├── models/              # Modelos de datos y estado
│   ├── elements.go      # Sistema y matriz de efectividad elemental
│   ├── spell.go         # Struct Spell y constructores
│   ├── item.go          # Struct Item, catálogo y efectos especiales
│   ├── enemy.go         # Struct Enemy y catálogo/bestiario
│   └── character.go     # Struct Character (héroe), getters/setters e inventario
└── game/                # Lógica de juego
    ├── combat.go        # Sistema de combate por turnos y acciones
    ├── inventory.go     # Interfaz interactiva de la mochila
    └── shop.go          # Sistema de compra y venta en tienda
```

---

## 🎓 Mapeo de Conceptos por Semana (S1 - S5)

### **UNIDAD 1: Programación con Go**
- **Semana 1 (Sintaxis, Condicionales, Bucles)**:
  - Declaración implícita/explícita de variables (`player := ...`, `var choice int`).
  - Evaluaciones condicionales `if/else` y `switch` para navegación en menús y cálculo de daños.
  - Bucles `for` infinitos para el Game Loop y combate por turnos (`for player.IsAlive() && enemy.IsAlive()`).
- **Semana 2 (Funciones y Módulos)**:
  - Organización en paquetes (`package models`, `package game`).
  - Múltiples valores de retorno `(Item, error)`.
  - Funciones como valores: El bestiario de enemigos en `enemy.go` utiliza un `map[string]func(int) *Enemy`.

### **UNIDAD 2: Estructuras de Datos y Objetos**
- **Semana 3 (Arrays, Slices, Maps)**:
  - **Slices**: Uso de `[]Item` para el inventario y `[]Spell` para los hechizos. Operaciones de `append` y eliminación mediante sub-slicing (`bag = append(bag[:i], bag[i+1:]...)`).
  - **Maps Anidados**: `map[string]map[string]float64` en `elements.go` para la matriz elemental.
  - **Range**: Recorrido de inventarios y catálogos con `for idx, item := range bag`.
- **Semana 4 (Structs, Métodos, Constructores)**:
  - Structs compuestas: `Character` contiene referencias a `*Item` (equipamiento).
  - Receivers por valor (`func (s Spell) Description()`) y por puntero (`func (c *Character) TakeDamage()`).
  - Constructores (Factory functions): `NewCharacter()`, `NewEnemy()`, `NewSpell()`, `NewItem()`.

### **UNIDAD 3: POO**
- **Semana 5 (Encapsulación y Manejo de Errores)**:
  - Encapsulación: Atributos privados no exportados (`hp`, `mp`, `gold`, `attack`).
  - Métodos Getters (`Name()`, `HP()`, `Gold()`).
  - Manejo de errores idiomático retornando `error` en `SpendGold()`, `SpendMP()` y `EquipWeapon()`.

---

## 🔮 Notas para la Semana 6: Interfaces y Polimorfismo

Cuando el curso avance a la **Semana 6 (Interfaces y Polimorfismo)**, este proyecto está preparado para ser refactorizado y evolucionar con los siguientes cambios:

### 1. Definición de la Interfaz `Combatant`
Actualmente, `Character` y `Enemy` son structs independientes con métodos similares. En la Semana 6 se creará una interfaz común:

```go
type Combatant interface {
    Name() string
    HP() int
    MaxHP() int
    TakeDamage(amount int)
    IsAlive() bool
    Attack() int
    Defense() int
}
```

### 2. Polimorfismo en el Sistema de Combate
El motor de combate en `game/combat.go` podrá recibir cualquier entidad que implemente `Combatant`, eliminando código duplicado entre jugador y enemigos:

```go
func ApplyDamage(attacker, defender Combatant, baseDamage int) {
    // Polimorfismo: Funciona indistintamente para Héroe o Enemigo
    rawDamage := baseDamage - defender.Defense()
    defender.TakeDamage(rawDamage)
}
```

### 3. Interfaz `Usable` para Ítems y Consumibles
Reemplazar la verificación manual `IsConsumable()` por una interfaz `Usable`:

```go
type Usable interface {
    Use(target *models.Character) string
}
```

Esto permitirá agregar nuevos tipos de ítems (pergaminos, trampas, elixires especiales) mediante el patrón polimórfico sin modificar el código del inventario.
