# Tappojoulu (PC, Linux and Windows)

One-screen co-op for 1–6 Santas, based on the [C64 Christmas edition](../c64-tappojoulu/): same
theme, tiles, monsters and songs, on a larger map.

![Title, day, night and ghosts](release/screenshots.png)

## Run

- **Linux:** unpack `release/tappojoulu-linux-x64.tar.gz` and run `./tappojoulu`. Needs glibc 2.34
  or newer, X11 (or XWayland) and OpenGL. Sound uses PulseAudio/PipeWire or ALSA.
- **Windows:** unpack `release/tappojoulu-windows-x64.zip` and run `tappojoulu.exe`.

| Flag | Effect |
|---|---|
| `-window` | Start in a window. F11 toggles full screen |
| `-mute` | No sound. Used automatically when there is no sound card |
| `-seed N` | Fixed world |
| `-demo N` | N bots play. `-skip S` fast-forwards the first S seconds |

## Controls

Press fire on a device to join. Any joined player's ready button starts the game. New players can
also join mid-game.

| | Gamepad | WASD | WASD + mouse | Arrows | IJKL |
|---|---|---|---|---|---|
| Move | Left stick, d-pad | WASD | WASD | Arrows | IJKL |
| Aim | Right stick, or where you walk | Where you walk | Mouse | Where you walk | Where you walk |
| Fire | A, RT, RB | Space | Left button | Right Ctrl, Num 0 | B |
| Dig, pick up, place | X, LT, LB | E | Right button | Right Shift, Num 1 | H |
| Bauble grenade | B | Q | Q | Enter, Num 2 | G |
| Rage | Y | R | R | Backspace, Num 3 | T |
| Ready | Start | Tab | Tab | Delete, Num Enter | 6 |

Both WASD columns are one player. Holding fire locks the aim when you aim by walking. Esc, P or
the pad's Back button pauses. F10 returns to the title screen. Three players on one keyboard may
hit its key rollover limit, so prefer pads.

## How to play

**Day.** Dig pits and clear rocks and trees. Then Santa's sleigh flies over and drops bundles. Pick
one up, carry it and place it piece by piece. When everyone is ready, the sleigh comes at once;
when everyone is ready again, the night starts.

| Bundle | Pieces | Use |
|---|---|---|
| Wooden crates | 4 | Walls. The horde walks around them if that is cheaper than breaking them |
| Spikes | 3 | Only into a pit, so dig first |
| Exploding parcel | 1 | Explodes when shot or broken, and sets off others |

- You cannot shoot while carrying. Fire drops the bundle.
- By day, the dig button also takes a placed piece back and refills a pit.
- Red dots show the horde's route. A yellow cross marks a block it would rather break.

**Night.** No digging, but you can still carry and place.

- **Friendly fire is always on.** Bullets hurt other Santas. Explosions hurt everyone, the thrower
  included.
- **Bullets destroy** crates and parcels. Spikes lie below the line of fire: they wear out in use
  and explosions destroy them.
- **Suits get bloody** from wounds and close kills. Wading through an ice hole washes them.

**Dead Santas** become ghosts that steer part of the horde, marked with their colour:

| Button | Ghost action |
|---|---|
| Fire | Plant a flag. The squad takes the cheapest route there, then attacks |
| Dig | Remove the flag, attack at once |
| Grenade | Swap the squad for the monsters closest to the cursor |

Orders end 45 seconds after the last monster has spawned, so a ghost cannot stall the night. The
dead return at dawn with 60 hp. The game ends when every Santa is dead at the same time, so a solo
player never gets to be a ghost. The horde grows with the number of players.

## Build

Needs Go 1.27, Python 3 and, for Linux, a C compiler and headers
(`apt install gcc libgl1-mesa-dev xorg-dev libasound2-dev`).

```sh
./build.sh
```

| Path | Content |
|---|---|
| `sim/` | All game logic, no graphics or sound. Also the bots |
| `synth.go` | SID-like synthesizer, port of the C64 `music.s`, plus sound effects |
| `draw.go`, `sprites.go`, `font.go` | Graphics, 480×270 |
| `input.go`, `main.go` | Devices, title screen, game loop |
| `tools/gen.py` | Converts the C64 `gfx.py` and `music.py` data into `data_gen.go` |

## Tests

```sh
go test ./...
```

They cover the rules, full bot games with 1–6 players (state is checked every fifth tick) and the
level of every song and effect. No display or sound card is needed. The bot games take about 45
seconds; `go test ./sim -run Bots -v` prints how far the bots got.

Not tested on hardware: gamepads, real sound output and the Windows build.
