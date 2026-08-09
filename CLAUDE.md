# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Repository purpose

This is course material for a university-level **Object-Oriented Programming (POO)** class taught in **Go**, run online with an **Aula Invertida (flipped classroom)** methodology. Students already know Python (programming logic) and Java (structured programming + OOP basics); this course teaches the same OOP concepts idiomatically in Go. Weekly folders (`w1`–`w6`, more added as the course progresses) hold short, standalone demo snippets used in the synchronous practice sessions; `rpg-project/` is the running integrator project that accumulates each week's concepts. The course is currently at **week 6** (Interfaces & Polymorphism); weeks 7–8 (concurrency, web/testing) have not been added yet.

Code identifiers (packages, structs, funcs) are written in **English** following Go conventions; **comments and console output are in Spanish** for pedagogical clarity. Keep this convention when adding or editing example code.

## Repository layout

- `w1/` … `w6/` — weekly standalone examples, one subfolder per topic covered that week (e.g. `w6/01`, `w6/02`, `w6/03`). Each `main.go` is a self-contained `package main` demo, often ending in a commented-out "reto" (challenge) exercise for students.
- `rpg-project/` — GoQuest, the console RPG that is the course's integrator project, built up incrementally as each unit's concepts are covered. See `rpg-project/README.md` for full game design and a week-by-week mapping of which concepts live where.
- No workspace (`go.work`) ties these modules together — each is built/run independently.

## Commands

There is no repo-wide build/test/lint setup — each folder with a `go.mod` is an independent Go module, and folders without one contain single-file demos runnable directly.

Run a weekly demo (works whether or not the folder has a `go.mod`, as long as it doesn't import a local package):
```bash
go run ./w6/01
```

Run the RPG project from its own directory:
```bash
cd rpg-project
go run main.go
```

Build the RPG project (produces `rpg.exe`, already gitignored):
```bash
cd rpg-project
go build -o rpg.exe main.go
```

Format/vet a specific module before committing changes to it:
```bash
go vet ./...
gofmt -l .
```

There are no automated tests in this repository yet (testing arrives in week 8).

Note: `w2/rpg-game` has a pre-existing module/import mismatch (`go.mod` declares `module rpg-game` but `main.go` imports `rpg_game/combat`), so `go build` fails there. This is example code, not something to silently "fix" unless the user asks — it may be intentionally left for students to debug, or simply stale.

## rpg-project architecture

Two packages: `models` (data/state) and `game` (interactive logic), wired together from `main.go` at the module root.

- `models/interfaces.go` — the week 6 payload. Defines `Combatant` (implemented implicitly by both `*Character` and `*Enemy`) and `Usable` (implemented by `*Item`), plus compile-time interface-satisfaction checks (`var _ Combatant = (*Character)(nil)`). Polymorphic helpers `ApplyDamage` and `PrintCombatStatus` operate on the `Combatant` interface so the same code path handles hero and enemy alike.
- `models/character.go`, `models/enemy.go` — the two concrete `Combatant` implementations. Fields are unexported (encapsulation, week 5) with getter methods; mutation happens through methods like `TakeDamage`, `SpendGold`, `EquipWeapon` that return `error` for invalid state changes.
- `models/item.go`, `models/spell.go` — `Item` (weapons/armor/potions, catalog + special effects like `Lifesteal`/`DrainMP`) and `Spell` (elemental attacks/heals/buffs), both with `New*` constructor functions.
- `models/elements.go` — the elemental effectiveness system: a nested `map[string]map[string]float64` matrix (Fire/Water/Earth/Wind/Dark) consulted by `ApplyDamage` to compute damage multipliers.
- `game/combat.go` — turn-based combat loop. Enemy turns and attack execution take `Combatant` interface values, not concrete types, so combat logic doesn't care whether it's fighting the player or an NPC.
- `game/inventory.go`, `game/shop.go` — bag management (equip/use/discard) and the buy/sell shop UI, both driving `*models.Character` directly through console prompts.

When extending the RPG project, prefer adding to existing files in `models/` or `game/` over creating new packages, and keep new behavior expressed through the `Combatant`/`Usable` interfaces where it fits the existing polymorphic design rather than type-switching on concrete structs.
