# Tappokäytävä C64

A Commodore 64 version of the web game, written in C (cc65) with the hot paths in 6502
assembly. It runs at a full 50 fps on PAL. Joystick in port 2.

| | |
|---|---|
| ![Title screen](screenshots/title.png) | ![Day: route preview](screenshots/day-route.png) |
| Title screen | Day: the red dots preview the zombies' route |
| ![Sandbag fort with a corridor](screenshots/fort-corridor.png) | ![Night 8: the horde in a corridor](screenshots/night8-horde.png) |
| A sandbag fort with one corridor in, night 2 | Night 8: the horde pushed into a line, blood everywhere |

## Run

- **VICE:** open `tappokaytava.d64` from the [releases page](https://github.com/yorak/killcorridor/releases) in `x64sc`, or drag it onto the window. Map a joystick
  or a keyset to **port 2**.
- **Real C64 / SD2IEC / Ultimate:** `LOAD"*",8` then `RUN`. `tappokaytava.prg` also works on
  its own. It has not been tested on real hardware.

## How to play

Survive as many nights as you can. Your score is your kill count.

| Input | Action |
|---|---|
| Stick | Move |
| Fire | Act in the current mode. Holding fire keeps your facing, so you can back off while shooting |
| SPACE | Mode: ASE (gun), KAIVA (dig), RAKENNA (build) |
| 1–4 | What to build (table below) |
| G | Grenade |
| R | Rage when the bar is full: faster fire, no overheating, half melee damage, slower zombies |
| N | Start the night now |
| P | Pause |

| Key | Build | Cost |
|---|---|---|
| 1 | Sandbag (säkki) | 1 earth (M) |
| 2 | Stone wall (muuri) | 2 stone (K) |
| 3 | Spikes (piikit), only in a pit | 1 stone |
| 4 | Barrel (tynnyri), explodes when shot | 2 stone + 1 earth |

- **Day** (60 s, later 40 s): digging grass leaves a pit and gives earth. Rocks and stone give
  stone, and trees give earth. Red dots preview the zombies' route. A red X marks a wall they
  would rather break than walk around.
- **Night:** zombies always take the cheapest route. Pits and water slow them, and spikes hurt
  them. Bullets pierce up to 3 zombies in a line, so build long straight corridors. The gun
  overheats (LÄMPÖ), so fire in bursts. Kill bloaters at range: they explode, which hurts you
  and breaks walls. Brutes smash walls fast.
- **Pickups:** a crate gives +2 grenades and a medkit +30 hp. **Dawn** gives +40 hp, +2 grenades,
  +5 earth and +3 stone.

## Build

Requires cc65 (tested with 2.19) and Python 3.

```sh
./build.sh
```

`build.sh` generates `gfx.s` from `gfx.py` (charset and sprites) and builds three programs:

| Output | Build flags | Purpose |
|---|---|---|
| `tk.prg` | (none) | Release |
| `tkbot.prg` | `-DBOT` | Built-in turret bot for balance tests |
| `tkprof.prg` | `-DPROF -DBOT` | Raster-line section profiler |

To make a disk image:

```sh
mkdir -p release; c1541 -format "tappokaytava,tk" d64 release/tappokaytava.d64 -write tk.prg "tappokaytava"
```

## Tests

The tests drive VICE through its remote monitor (`test/vh.py`). Requirements:

- VICE `x64sc` (tested with 3.7.1).
- A virtual display on `:99`, started with `Xvfb :99 -screen 0 1024x768x24 &`.
- The C64 ROMs. Debian's `vice` package ships without them. Copy `kernal-901227-03.bin`,
  `basic-901226-01.bin` and `chargen-901225-01.bin` from VICE's source tree
  (`vice/data/C64/`) into `/usr/share/vice/C64/`.

Run from this folder. Outputs (screenshots, logs) land here and are git-ignored.

| Command | What it checks |
|---|---|
| `python3 test/functest.py` | Pause, pickups, grenade, rage, death → high score → new game |
| `python3 test/stress.py` | Night 8 with fast spawning: zombie count, fps, frame overruns |
| `python3 test/bal.py <scenario> <seeds> <port>` | Bot plays until it dies. Scenarios: `open`, `opens`, `fort`, `fort_spikes`, `fort2`, `fort2s`, `fort3`. Example: `python3 test/bal.py fort3 11,22 6521` |
| `python3 test/profile.py` | Raster lines per section (needs `tkprof.prg`) |
| `python3 test/day.py` | Scripted digging and building, with screenshots |

Results at release: 50 fps in normal play and about 49 fps with 36–40 zombies on screen. The
stationary bot dies at a median of about night 4, with a range of nights 2 to 12+. A player who
moves, repairs walls and uses grenades should do better.

## Technical notes

- **Memory:** VIC bank 3. Screen `$C000`, charset `$C800`, sprites `$E000`, `HIMEM=$C000`. The map
  arrays are page-aligned at `$9800`–`$B7FF`: map, hp, flags, occupancy, tile variant, two flow
  buffers and a queue flag.
- **Display:** multicolor character mode. Zombies are characters (one per cell). Gibs and
  explosions are sprites with 8.8 fixed-point physics in assembly.
- **Raster IRQ:** splits at line 68 (field background and shake scroll) and line 250 (HUD,
  frame flag, KERNAL keyboard scan). The CIA IRQ is disabled.
- **Pathfinding:** a flow field toward the player, computed with SPFA. It is time-sliced into
  main-loop idle time and double-buffered. Floor costs: grass 1, pit 3, spikes 3, water 2.
  Walls cost `16 + hp/2` (capped at 63), so zombies detour around cheap walls and smash through
  when the detour is longer.
