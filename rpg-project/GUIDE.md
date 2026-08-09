# ⚔️ GoQuest — Guía del Jugador

Esta es la guía de referencia de **GoQuest**: todo lo que existe hoy en el juego —
clases, estadísticas, ítems, hechizos, enemigos, jefes, talentos y misiones — en
un solo lugar. Si buscas cómo está construido el proyecto en código, esa es la
otra guía: [`README.md`](README.md). Esta es solo para jugar.

## 📋 Índice

- [Cómo empezar](#cómo-empezar)
- [Las 3 clases](#las-3-clases)
- [El sistema de 4 estadísticas](#el-sistema-de-4-estadísticas)
- [Elementos](#elementos)
- [Efectos de estado](#efectos-de-estado)
- [Hechizos](#hechizos)
- [Ítems](#ítems)
- [Bestiario](#bestiario)
- [Jefes](#jefes)
- [Talentos](#talentos)
- [Misiones](#misiones)
- [Exploración](#exploración)
- [Economía y tienda](#economía-y-tienda)

---

## Cómo empezar

Al iniciar partida eliges un nombre y una clase. Desde el menú principal puedes:
Explorar la mazmorra, Enfrentar a un Jefe (por elección propia, cuando quieras),
abrir tu Inventario, visitar la Tienda, ver tus Estadísticas o revisar tus
Misiones.

En combate, cada turno eliges entre: Atacar con Arma, Lanzar Hechizo, Usar
Consumible, Cambiar Arma, Cambiar Armadura o Huir (40% de probabilidad base,
mejorable con el talento Pies Ligeros, tope 95%).

---

## Las 3 clases

| Clase | Vida | Maná | Atq. Físico | Atq. Mágico | Def. Física | Def. Mágica | Oro inicial |
|---|---|---|---|---|---|---|---|
| 🛡️ Warrior | 120 | 30 | 22 | 4 | 10 | 4 | 50 |
| 🔮 Mage | 75 | 90 | 4 | 20 | 3 | 8 | 75 |
| 🗡️ Rogue | 95 | 55 | 16 | 8 | 5 | 6 | 60 |

**Equipo y hechizo inicial:**
- **Warrior**: Espada Corta de Hierro (+10 Atq. Físico), Armadura de Cuero (+5 Def. Física), hechizo *Grito de Guerra* (Buff).
- **Mage**: Varita de Aprendiz (+5 Atq. Físico, efecto BoostMagic +10), Túnica Básica (+2 Def. Física), hechizos *Bola de Fuego* y *Ráfaga de Hielo* (Damage).
- **Rogue**: Dagas Gemelas (+12 Atq. Físico, Viento, efecto DrainMP +3), Chaqueta Reforzada (+4 Def. Física), hechizo *Golpe Sombrío* (Damage).

Todos empiezan además con 2× Poción de Vida y el hechizo *Curación Menor* (Heal), y con las 4 misiones iniciales (ver [Misiones](#misiones)).

---

## El sistema de 4 estadísticas

El Ataque y la Defensa están separados en **Física** y **Mágica**:

- **Ataque Físico** — daño de tus ataques con arma y de los movimientos "Físicos" de los enemigos. Choca siempre contra la **Defensa Física** del objetivo.
- **Ataque Mágico** — daño (y curación) de tus hechizos y de los movimientos "Mágicos" de los enemigos. Choca siempre contra la **Defensa Mágica** del objetivo.
- **Defensa Física** / **Defensa Mágica** — reducen el daño físico/mágico recibido respectivamente.

Tu Ataque Físico efectivo suma tu arma equipada; tu Ataque Mágico efectivo suma
el efecto ✨ *BoostMagic* de tu arma/armadura si la tienen; tu Defensa Física
efectiva suma tu armadura equipada. El daño siempre tiene un piso de 1, y luego
se multiplica por el modificador elemental.

---

## Elementos

5 elementos: `Fire`, `Water`, `Earth`, `Wind`, `Dark`.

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

💥 x2.0 Súper efectivo · 🛡️ x0.5 Resistido · ⛔ x0.0 Inmune (solo Dark vs Dark).

---

## Efectos de estado

Buffs, debuffs y daño-por-turno con duración limitada (en turnos):

| Efecto | Estadística afectada | Magnitud | Duración | Cómo se obtiene |
|---|---|---|---|---|
| Furia de Batalla | Buff Ataque Físico | +8 | 3 | Hechizo *Grito de Guerra* (Warrior) |
| Debilidad | Debuff Ataque Físico | -4 | 3 | Armas con efecto DebuffAttack · Esqueleto Guerrero |
| Fractura | Debuff Defensa Física | -3 | 3 | Armas con efecto DebuffDefense · Espectro de Hielo |
| Maldición Debilitante | Debuff Ataque Mágico | -4 | 3 | Mago Arcano Oscuro |
| Escudo de Piedra / Piel Pétrea | Buff Defensa Física | +6 a +10 | 3 | Gólem de Piedra, Gólem Primigenio |
| Escamas Endurecidas | Buff Defensa Física | +6 | 3 | Gran Dragón Carmesí |
| Escamas Abisales | Buff Defensa Mágica | +10 | 3 | Leviatán de las Profundidades |
| Maldición Real | Debuff Ataque Mágico | -5 | 3 | Rey de los Huesos |
| Quemadura | Daño por turno (Fire) | 5/turno | 3 | Demonio de Fuego |
| Aturdimiento | Impide actuar | — | 1 | Rugido de un jefe |
| Furia Dracónica | Buff Ataque Físico (jefes) | +12 | Resto del combate | Cualquier jefe al caer a ≤50% HP |

---

## Hechizos

| Hechizo | Clase | Elemento | Tipo | Costo MP | Poder |
|---|---|---|---|---|---|
| Grito de Guerra | Warrior | — | Buff (Ataque Físico) | 6 | 8 |
| Bola de Fuego | Mage | Fire | Daño | 8 | 35 |
| Ráfaga de Hielo | Mage | Water | Daño | 6 | 25 |
| Golpe Sombrío | Rogue | Dark | Daño | 7 | 30 |
| Curación Menor | Todas | — | Curación | 8 | 30 |

El daño/curación real de un hechizo es **Ataque Mágico efectivo + Poder del
hechizo**, así que escala con tu clase y tu equipo, no solo con el hechizo.

---

## Ítems

### Armas (catálogo de tienda)

| Arma | Bonus Atq. Físico | Elemento | Efecto | Precio |
|---|---|---|---|---|
| Gran Espada de Hierro | +25 | — | — | 120 |
| Espada Flamante | +20 | Fire | — | 150 |
| Martillo de Escarcha | +18 | Water | Debuff Atq. Físico -4 | 160 |
| Daga Ácida | +12 | Earth | Debuff Def. Física -3 | 110 |
| Báculo Arcano | +8 | — | ✨ BoostMagic +15 | 140 |
| Hoja Sangrienta | +15 | Dark | 🩸 Lifesteal 20% | 180 |
| Arco Tormenta | +16 | Wind | 🌀 DrainMP +5 | 170 |

### Armaduras

| Armadura | Bonus Def. Física | Efecto | Precio |
|---|---|---|---|
| Armadura de Cuero | +5 | — | 40 |
| Malla de Hierro | +10 | — | 100 |
| Túnica de Mago | +3 | ✨ BoostMagic +8 | 130 |
| Escamas de Dragón | +15 | — | 250 |

### Consumibles

| Consumible | Efecto | Precio |
|---|---|---|
| Poción de Vida | Restaura 30 Vida | 20 |
| Super Poción | Restaura 80 Vida | 50 |
| Elixir de Maná | Restaura 20 Maná | 25 |
| Gran Elixir Maná | Restaura 50 Maná | 60 |

Los efectos de arma (DebuffAttack/DebuffDefense/Lifesteal/DrainMP/BoostMagic) se
activan automáticamente al atacar con esa arma equipada.

---

## Bestiario

Cada enemigo elige uno de sus movimientos al azar por turno, con el ataque
físico básico como opción más probable:

| Enemigo | Elemento | Movimientos (nombre — tipo — peso) |
|---|---|---|
| Goblin del Bosque | Earth | Mordisco (Físico, 70) · Lanza Piedras (Mágico, 30) |
| Esqueleto Guerrero | Dark | Tajo Óseo (Físico, 65) · Toque Espectral (Debuff Atq. Físico, 35) |
| Orco Brutal | — | Golpe Brutal (Físico, 75) · Grito de Guerra Orco (Buff Atq. Físico, 25) |
| Demonio de Fuego | Fire | Garra Ardiente (Físico, 55) · Bola de Fuego (Mágico, 30) · Quemadura (DoT, 15) |
| Espectro de Hielo | Water | Golpe Fantasmal (Físico, 60) · Ráfaga Helada (Mágico, 30) · Escarcha Debilitante (Debuff Def. Física, 10) |
| Gólem de Piedra | Earth | Puño de Piedra (Físico, 60) · Piel Pétrea (Buff Def. Física, 40) |
| Halcón de Tormenta | Wind | Picotazo (Físico, 55) · Ráfaga Cortante (Mágico, 45) |
| Mago Arcano Oscuro | Dark | Golpe de Báculo (Físico, 40) · Rayo Oscuro (Mágico, 35) · Maldición Debilitante (Debuff Atq. Mágico, 25) |

Aparecen al azar al explorar (nivel escalado al tuyo); un 30% de los combates
comunes son una oleada de 2 enemigos.

---

## Jefes

Se eligen libremente desde **"Enfrentar a un Jefe"** en el menú principal —
nunca aparecen durante la exploración. Cada uno se construye siempre a su
**nivel recomendado** fijo (no al tuyo), así que la dificultad mostrada es real.
Pelean siempre en solitario, y todos entran en **fase de furia** (+12 Ataque
Físico el resto del combate) al caer al 50% de su HP máximo o menos.

| Jefe | Elemento | Nivel recomendado | Perfil | Movimientos |
|---|---|---|---|---|
| Gólem Primigenio | Earth | 2 | Tanque lento, buen primer jefe | Golpe Sísmico (Físico) · Piel de Piedra Ancestral (Buff Def. Física) · Lanzazo de Tierra (Mágico) |
| Rey de los Huesos | Dark | 4 | Híbrido físico/mágico no-muerto | Tajo del Rey Caído (Físico) · Rayo Umbrío (Mágico) · Maldición Real (Debuff Atq. Mágico) |
| Coloso de Tormenta | Wind | 6 | Rápido y agresivo, puede aturdirte | Embiste de Tormenta (Físico) · Descarga de Rayo (Mágico) · Rugido Ensordecedor (Aturdimiento) |
| Leviatán de las Profundidades | Water | 8 | Muy resistente, ofensiva mágica pesada | Coletazo Abisal (Físico) · Torrente Profundo (Mágico) · Escamas Abisales (Buff Def. Mágica) |
| Gran Dragón Carmesí | Fire | 10 | Jefe final: equilibrado y letal | Garra Feroz (Físico) · Aliento de Fuego (Mágico) · Rugido Aterrador (Aturdimiento) · Escamas Endurecidas (Buff Def. Física) |

**Consejo:** si un jefe te resulta imposible, prueba uno de nivel recomendado
más bajo primero, o sube de nivel (y elige talentos) antes de reintentar — el
menú te avisa con ⚠️ si estás por debajo del nivel recomendado.

---

## Talentos

Al subir de nivel, tu Vida y Maná máximos crecen automáticamente (con curación
completa incluida). Para el resto de mejoras, eliges 1 de 3 talentos ofrecidos
al azar de este pool de 8, cada uno en un nivel de potencia:

| Talento | Efecto | Base | Plus (+) | Extra Plus (++) |
|---|---|---|---|---|
| Fuerza Bruta | Ataque Físico | +6 | +10 | +15 |
| Mente Arcana | Ataque Mágico | +6 | +10 | +15 |
| Piel de Acero | Defensa Física | +5 | +9 | +14 |
| Barrera Mística | Defensa Mágica | +5 | +9 | +14 |
| Vitalidad | Vida Máxima (cura completa) | +25 | +45 | +70 |
| Pozo de Maná | Maná Máximo (restaura completo) | +15 | +28 | +45 |
| Sed de Sangre | Robavida permanente en ataques físicos | +5% | +9% | +14% |
| Pies Ligeros | Bonus permanente a probabilidad de huir | +8% | +15% | +25% |

Normalmente las 3 opciones son de tier **Base**, con una chance baja (12% Plus,
3% Extra Plus, por opción) de salir potenciadas. En niveles **múltiplos de 5**
las 3 opciones son **Plus**; en **múltiplos de 10**, las 3 son **Extra Plus**.
Un mismo talento puede volver a aparecer en niveles futuros y sus bonos se
acumulan.

---

## Misiones

Se otorgan automáticamente al crear personaje:

| Misión | Objetivo | Recompensa |
|---|---|---|
| Cazador de Goblins | Derrotar 3× Goblin del Bosque | 50 Oro + Poción de Vida |
| Exterminador | Derrotar 5 enemigos (cualquiera) | 80 Oro |
| El Acecho del Esqueleto | Derrotar 2× Esqueleto Guerrero | 40 Oro + Elixir de Maná |
| El Desafío del Dragón | Derrotar al Gran Dragón Carmesí | 200 Oro + Escamas de Dragón |

El progreso se actualiza automáticamente al ganar combates; las recompensas se
reclaman manualmente desde "Ver Misiones" en el menú principal.

---

## Exploración

La opción "Explorar Mazmorra" del menú principal tiene 6 resultados posibles:

| Resultado | Probabilidad | Qué pasa |
|---|---|---|
| Combate | 55% | Enfrentas 1 enemigo (70%) o una oleada de 2 (30%) |
| Encontrar Oro | 15% | Oro aleatorio (10-40, más alto cuanto mayor tu nivel) |
| Encontrar Objeto | 12% | Poción de Vida o Elixir de Maná al azar |
| Trampa | 10% | Sufres 5-15 de daño directo |
| Mercader Ambulante | 5% | Mini-tienda con 2 objetos aleatorios del catálogo |
| Nada | 3% | El camino está en silencio, sin efecto |

---

## Economía y tienda

- Comprar ítems del catálogo consume oro; venderlos desde tu mochila da el
  **50% de su precio de compra**.
- El oro y la XP de un combate se otorgan por cada enemigo derrotado (en una
  oleada, se suman todos).
- El mercader ambulante de exploración usa el mismo catálogo que la tienda
  principal, solo que ofrece 2 objetos al azar en vez del catálogo completo.
