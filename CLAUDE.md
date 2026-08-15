# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Repository purpose

This is course material for a university-level **Object-Oriented Programming (POO)** class taught in **Go**, run online with an **Aula Invertida (flipped classroom)** methodology. Students already know Python (programming logic) and Java (structured programming + OOP basics); this course teaches the same OOP concepts idiomatically in Go. Weekly folders (`w1`–`w7`, more added as the course progresses) hold short, standalone demo snippets used in the synchronous practice sessions; `rpg-project/` is the running integrator project that accumulates each week's concepts.

The course is in its **final week (8: web services, serialization, testing)**. The weekly folders reach **week 7** (concurrency). `rpg-project/` finished its 13-block roadmap (`ROADMAP.md`) and has already started on week 8 material: it has a working save/load system built on DTOs (`models/savegame.go`, marked `SERIALIZACIÓN EJEMPLO`). The remaining week-8 work — a multiplayer web boss fight, plus a CTB speed rework, a bestiary and revival mechanics — is planned in `ROADMAP-SEMANA8.md`. There are still no tests anywhere in the repo.

Code identifiers (packages, structs, funcs) are written in **English** following Go conventions; **comments and console output are in Spanish** for pedagogical clarity. Keep this convention when adding or editing example code.

## Repository layout

- `w1/` … `w7/` — weekly standalone examples, one subfolder per topic covered that week (e.g. `w6/01`, `w6/02`, `w6/03`). Each `main.go` is a self-contained `package main` demo, often ending in a commented-out "reto" (challenge) exercise for students.
- `rpg-project/` — GoQuest, the console RPG that is the course's integrator project, built up incrementally as each unit's concepts are covered. `rpg-project/README.md` maps concepts to weeks and describes the architecture; `rpg-project/GUIDE.md` is the player-facing reference (classes, items, bestiary, bosses).
- Two roadmaps at the repo root, both written to be handed to agents one block per fresh chat:
  - `ROADMAP.md` — the 13 blocks that built the game. **All complete; treat it as a finished record and do not edit it.**
  - `ROADMAP-SEMANA8.md` — the **active** plan (blocks A–I) for the final week. This is where current work comes from.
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

Build the RPG project (produces `rpg.exe`; both it and the `saves/` directory the game
writes are already gitignored):
```bash
cd rpg-project
go build -o rpg.exe main.go
```

Format/vet a specific module before committing changes to it:
```bash
go vet ./...
gofmt -l .
```

There are still no automated tests in this repository. `rpg-project/` does use
goroutines/channels/`sync` since its Bloque 12, so a race check is part of its own
verification protocol even without test files:
```bash
cd rpg-project
go test -race ./...   # requires cgo enabled (CGO_ENABLED=1) and a C toolchain
```

Since there are no tests, the established way to verify a change to the RPG is a **simulated
playthrough over stdin**: write the keystrokes to a file, pipe it into the compiled binary,
and grep the output for the expected messages (and for `panic`). Every block in both
roadmaps was verified this way — follow the same pattern:
```bash
cd rpg-project && go build -o /tmp/rpg.exe main.go
{ echo "1"; echo "1"; echo "Heroe"; echo "1"; echo "10"; } > /tmp/in.txt
timeout 15 /tmp/rpg.exe < /tmp/in.txt > /tmp/out.txt 2>&1
grep -c "panic" /tmp/out.txt   # must be 0
```

Note: `w2/rpg-game` has a pre-existing module/import mismatch (`go.mod` declares `module rpg-game` but `main.go` imports `rpg_game/combat`), so `go build` fails there. This is example code, not something to silently "fix" unless the user asks — it may be intentionally left for students to debug, or simply stale.

## rpg-project architecture

Two packages: `models` (data/state) and `game` (interactive logic, reads stdin/writes stdout), wired together from `main.go` at the module root. Full per-file breakdown lives in `rpg-project/README.md`; the summary below covers the load-bearing pieces.

`models` never reads stdin, but it is not entirely free of output: `PrintCombatStatus`
(`interfaces.go`) and the spell-learned message in `Character.levelUp` (`character.go`) both
`fmt.Printf` directly. They're the only two, and they matter for block D — anything that
extracts the engine from the console has to deal with them.

- `models/interfaces.go` — the week 6 payload. Defines `Combatant` (implemented implicitly by both `*Character` and `*Enemy`), `Usable` (implemented by `*Item`), and `Resistant` (optional, elemental resistance via accessories), plus compile-time interface-satisfaction checks (`var _ Combatant = (*Character)(nil)`). Polymorphic helpers `ApplyDamage` and `PrintCombatStatus` operate on the `Combatant` interface so the same code path handles any ally or enemy alike.
- `models/character.go`, `models/enemy.go` — the two concrete `Combatant` implementations. Fields are unexported (encapsulation, week 5) with getter methods; mutation happens through methods like `TakeDamage`, `EquipWeapon`, `ApplyTalent` that return `error` for invalid state changes. `Character` also owns talents, combat triggers (`trigger.go`) and quests (`quest.go`); `Enemy` owns its moveset (`enemy_move.go`), boss phases (`boss_phase.go`), status resistance and loot table.
- `models/class.go` — `ClassRegistry`: a `map[string]ClassDefinition` with each of the 7 playable classes' base stats, starting equipment and starting spells. Adding a class is a map entry, not a constructor change.
- `models/item.go`, `models/spell.go`, `models/spellbook.go` — `Item` (weapons/armor/accessories/consumables/tomes, with rarity and special effects like `Lifesteal`/`DrainMP`/`MagicDefense`) and `Spell` (a typed `SpellType`: damage/heal/buff/debuff/DoT/drain plus the risk-reward set RiskyPhysical/RiskyMagic/HPToMP/Gamble; area-of-effect is a separate `targetsAll` flag, not a type), plus `SpellBook`, the per-class per-level spell progression consulted on level-up.
- `models/elements.go` — the elemental effectiveness system: a nested `map[string]map[string]float64` matrix over 7 elements (Fire/Water/Ice/Earth/Wind/Dark/Light) consulted by `ApplyDamage` to compute damage multipliers.
- `models/talent.go`, `models/trigger.go` — the level-up talent pool (numeric stat boosts plus class-restricted "trick" talents) and the `CombatTrigger` event system (probability + per-combat use limit) that the trick talents build on.
- `models/roster.go`, `models/party.go` — `Roster` (every character the player has created) and `Party` (up to 4 active members; shared gold/bag live here, equipment stays per-character). `Party.XPBonusMultiplier` implements the small-party XP bonus.
- `models/boss.go`, `models/zone.go` — `BossRoster` (boss encounters, always fought solo, with a recommended-composition hint) and `ZoneRegistry` (explorable biomes, each restricting the common-enemy pool to a themed subset).
- `game/combat.go` — the turn-based engine. Builds a per-round initiative queue mixing allies and enemies sorted by Speed; `enemyTurn`/attack execution take `Combatant` interface values, not concrete types, so combat logic doesn't care whether it's fighting the player or an NPC. Prints an end-of-combat summary (turns, damage dealt/received per member, best hit) built from `CombatLogger`'s event history.
- `game/combat_log.go` — `CombatLogger`: a producer/consumer channel pattern (week 7) that accumulates `CombatEvent`s from a dedicated goroutine while combat runs.
- `game/exploration.go`, `game/bossmenu.go` — the 11-outcome exploration roll (zone-scoped) and the boss-selection menu; both use a `time.Ticker` + `select`/`time.After` loading animation, and exploration rolls its enemy encounter on a separate goroutine via a channel.
- `game/inventory.go`, `game/shop.go` — bag/equipment management (equip/use/discard, with a stat comparison shown before confirming a new equip) and the buy/sell/tome shop UI, both driving `*models.Party` (shared bag/gold) and `*models.Character` (per-member equipment) through console prompts.
- `models/savegame.go`, `game/savefile.go` — the save/load system, and the reference example for week 8's serialization topic (look for `SERIALIZACIÓN EJEMPLO`). Since every domain struct has unexported fields, `encoding/json` can't see them, so `savegame.go` defines exported **DTOs** with `json` tags plus `toDTO`/`toX` conversions that live inside `package models` to reach the private fields. Two details worth knowing before touching it: the party is saved as **indices into the roster** (both share the same `*Character` pointers, compared by `==` elsewhere), and `CombatTrigger.Effect` is a `func` that cannot be serialized — so triggers aren't saved at all; `Character.appliedTalents` is, and `RebuildTriggersFromTalents` recreates them on load. `game/savefile.go` holds only the file/menu layer over 3 slots in `saves/`.

When extending the RPG project, check **`ROADMAP-SEMANA8.md`** first — if the request matches a lettered block that isn't checked off in its Progreso list, implement only that block, in order, and follow its conventions. (`ROADMAP.md` is the completed record of how the game got here; read it for context, but don't edit it.) Prefer adding to existing files in `models/` or `game/` over creating new packages, and keep new behavior expressed through the `Combatant`/`Usable` interfaces where it fits the existing polymorphic design rather than type-switching on concrete structs.

Two things to know before touching `game/combat.go` (1000+ lines, and the file nearly every
block converges on): it is currently **100% blocking console I/O** — all combat state lives
in local variables of `StartCombat`, and player decisions come from `fmt.Scan` calls deep in
the call stack — and there is **no DTO for `Enemy`**, so a combat cannot be serialized today.
Block D of the week-8 roadmap is what changes both; until then, assume anything needing
combat state outside the console has to go through that refactor first.
