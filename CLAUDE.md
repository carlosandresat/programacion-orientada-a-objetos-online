# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Repository purpose

This is course material for a university-level **Object-Oriented Programming (POO)** class taught in **Go**, run online with an **Aula Invertida (flipped classroom)** methodology. Students already know Python (programming logic) and Java (structured programming + OOP basics); this course teaches the same OOP concepts idiomatically in Go. Weekly folders (`w1`–`w6`, more added as the course progresses) hold short, standalone demo snippets used in the synchronous practice sessions; `rpg-project/` is the running integrator project that accumulates each week's concepts. The weekly folders are currently at **week 6** (Interfaces & Polymorphism); `rpg-project/` itself has gone further, through its own 13-block roadmap (`ROADMAP.md`), reaching **week 7** (concurrency — goroutines/channels/`sync`, see `rpg-project/README.md`). Week 8 (web/serialization/testing) has not been added yet.

Code identifiers (packages, structs, funcs) are written in **English** following Go conventions; **comments and console output are in Spanish** for pedagogical clarity. Keep this convention when adding or editing example code.

## Repository layout

- `w1/` … `w6/` — weekly standalone examples, one subfolder per topic covered that week (e.g. `w6/01`, `w6/02`, `w6/03`). Each `main.go` is a self-contained `package main` demo, often ending in a commented-out "reto" (challenge) exercise for students.
- `rpg-project/` — GoQuest, the console RPG that is the course's integrator project, built up incrementally as each unit's concepts are covered. Its own `ROADMAP.md` (repo root) tracks 13 implementation blocks; `rpg-project/README.md` maps concepts to weeks and describes the architecture, `rpg-project/GUIDE.md` is the player-facing reference (classes, items, bestiary, bosses).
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

There are no automated tests in this repository yet (testing arrives in week 8). `rpg-project/` does use goroutines/channels/`sync` since its Bloque 12 (see `ROADMAP.md`), so a race check is part of its own verification protocol even without test files:
```bash
cd rpg-project
go test -race ./...   # requires cgo enabled (CGO_ENABLED=1) and a C toolchain
```

Note: `w2/rpg-game` has a pre-existing module/import mismatch (`go.mod` declares `module rpg-game` but `main.go` imports `rpg_game/combat`), so `go build` fails there. This is example code, not something to silently "fix" unless the user asks — it may be intentionally left for students to debug, or simply stale.

## rpg-project architecture

Two packages: `models` (data/state, no console I/O) and `game` (interactive logic, reads stdin/writes stdout), wired together from `main.go` at the module root. Full per-file breakdown lives in `rpg-project/README.md`; the summary below covers the load-bearing pieces.

- `models/interfaces.go` — the week 6 payload. Defines `Combatant` (implemented implicitly by both `*Character` and `*Enemy`), `Usable` (implemented by `*Item`), and `Resistant` (optional, elemental resistance via accessories), plus compile-time interface-satisfaction checks (`var _ Combatant = (*Character)(nil)`). Polymorphic helpers `ApplyDamage` and `PrintCombatStatus` operate on the `Combatant` interface so the same code path handles any ally or enemy alike.
- `models/character.go`, `models/enemy.go` — the two concrete `Combatant` implementations. Fields are unexported (encapsulation, week 5) with getter methods; mutation happens through methods like `TakeDamage`, `EquipWeapon`, `ApplyTalent` that return `error` for invalid state changes. `Character` also owns talents, combat triggers (`trigger.go`) and quests (`quest.go`); `Enemy` owns its moveset (`enemy_move.go`), boss phases (`boss_phase.go`), status resistance and loot table.
- `models/class.go` — `ClassRegistry`: a `map[string]ClassDefinition` with each of the 7 playable classes' base stats, starting equipment and starting spells. Adding a class is a map entry, not a constructor change.
- `models/item.go`, `models/spell.go`, `models/spellbook.go` — `Item` (weapons/armor/accessories/consumables/tomes, with rarity and special effects like `Lifesteal`/`DrainMP`/`MagicDefense`) and `Spell` (damage/heal/buff/debuff/DoT/drain/risky/gamble/area), plus `SpellBook`, the per-class per-level spell progression consulted on level-up.
- `models/elements.go` — the elemental effectiveness system: a nested `map[string]map[string]float64` matrix over 7 elements (Fire/Water/Ice/Earth/Wind/Dark/Light) consulted by `ApplyDamage` to compute damage multipliers.
- `models/talent.go`, `models/trigger.go` — the level-up talent pool (numeric stat boosts plus class-restricted "trick" talents) and the `CombatTrigger` event system (probability + per-combat use limit) that the trick talents build on.
- `models/roster.go`, `models/party.go` — `Roster` (every character the player has created) and `Party` (up to 4 active members; shared gold/bag live here, equipment stays per-character). `Party.XPBonusMultiplier` implements the small-party XP bonus.
- `models/boss.go`, `models/zone.go` — `BossRoster` (boss encounters, always fought solo, with a recommended-composition hint) and `ZoneRegistry` (explorable biomes, each restricting the common-enemy pool to a themed subset).
- `game/combat.go` — the turn-based engine. Builds a per-round initiative queue mixing allies and enemies sorted by Speed; `enemyTurn`/attack execution take `Combatant` interface values, not concrete types, so combat logic doesn't care whether it's fighting the player or an NPC. Prints an end-of-combat summary (turns, damage dealt/received per member, best hit) built from `CombatLogger`'s event history.
- `game/combat_log.go` — `CombatLogger`: a producer/consumer channel pattern (week 7) that accumulates `CombatEvent`s from a dedicated goroutine while combat runs.
- `game/exploration.go`, `game/bossmenu.go` — the 11-outcome exploration roll (zone-scoped) and the boss-selection menu; both use a `time.Ticker` + `select`/`time.After` loading animation, and exploration rolls its enemy encounter on a separate goroutine via a channel.
- `game/inventory.go`, `game/shop.go` — bag/equipment management (equip/use/discard, with a stat comparison shown before confirming a new equip) and the buy/sell/tome shop UI, both driving `*models.Party` (shared bag/gold) and `*models.Character` (per-member equipment) through console prompts.

When extending the RPG project, check `ROADMAP.md` first — if the request matches a numbered block that isn't checked off in its Progreso list, implement only that block, in order, and follow its own conventions section. Prefer adding to existing files in `models/` or `game/` over creating new packages, and keep new behavior expressed through the `Combatant`/`Usable` interfaces where it fits the existing polymorphic design rather than type-switching on concrete structs.
