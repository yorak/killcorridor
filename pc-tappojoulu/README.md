# Tappojoulu (PC, Linux and Windows)

One-screen co-op for 1–6 Santas, based on the [C64 Christmas edition](../c64-tappojoulu/): same
theme, monsters and songs, on a larger map, with lit and very bloody graphics.

![Title, day, Suurkrampus and night 6 with five ghosts](release/screenshots.jpg)

## Run

- **Linux:** unpack `release/tappojoulu-linux-x64.tar.gz` and run `./tappojoulu`. Needs glibc 2.34
  or newer, X11 (or XWayland) and OpenGL. Sound uses PulseAudio/PipeWire or ALSA.
- **Windows:** unpack `release/tappojoulu-windows-x64.zip` and run `tappojoulu.exe`.

| Flag | Effect |
|---|---|
| `-window` | Start in a window. F11 toggles full screen |
| `-mute` | No sound. Used automatically when there is no sound card |
| `-quality N` | Picture detail, 2–4. By default it starts at 4 and drops by itself if the graphics card cannot keep up |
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
| Exploding parcel | 1 | Explodes when shot, burned or broken, and sets off others |
| Special weapon | 1 | Walk over it to take it. When the ammo runs out you are back to the rifle |

- You cannot shoot while carrying. Fire drops the bundle, except a parcel, which it throws.
- By day, the dig button also takes a placed piece back and refills a pit.
- Red dots show the horde's route. A yellow cross marks a block it would rather break.

**Night.** No digging, but you can still carry and place.

- **Friendly fire is always on.** Bullets hurt other Santas. Explosions hurt everyone, the thrower
  included.
- **Bullets destroy** crates and parcels. Spikes lie below the line of fire: they wear out in use
  and explosions destroy them.
- **Suits get bloody** from wounds and close kills. Wading through an ice hole washes them.

**Things that go wrong**

| Hazard | What happens |
|---|---|
| Spikes | Santas fall on them too: 34 hp and stuck for a moment |
| Explosions, shotgun, boss | Throw everybody nearby, often into the pit you just dug |
| Parcels | A hit or a fire lights the fuse, also when it is in your hands. Throw it |
| Fire | Burns down crates and trees, sets off parcels, and burning monsters run faster and spread it. Water puts a Santa out |
| Ice | You slide. Digging or blowing it up opens a hole |
| Hell gates | Standing on one at night burns and throws you off |

| Weapon | Note |
|---|---|
| Shotgun | Shoves its targets |
| Flamethrower | Lights everything, your walls included |
| Rockets | Do not fly quite straight |

**It gets worse.** Elves and snowmen from night 2, trolls from night 3. From night 3 a dark sleigh
bombs you with lit parcels, and some of Santa's own deliveries arrive already burning. From night 4
some nights have a blizzard that pushes everybody around, and every fourth night brings
Suurkrampus, who charges through walls. Snow covers most of the blood each morning.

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
| `draw.go`, `gfx.go`, `assets/shaders/` | Deferred renderer, 1920×1080: lights, shadows, bloom, gore decals |
| `view.go` | Turns the simulation's events into blood, sparks and sounds |
| `hud.go` | HUD, title, pause and game-over screens |
| `tools/render/` | Models all sprites as distance fields and ray-marches them into `assets/*.png`. Run `go run ./tools/render assets` after changing a model (under 2 minutes) |
| `assets/fonts/` | Bebas Neue and Creepster, SIL Open Font License |
| `input.go`, `main.go` | Devices, title screen, game loop |
| `tools/gen.py` | Converts the C64 `music.py` data into `data_gen.go` |

## Tests

```sh
go test ./...
```

They cover the rules, full bot games with 1–6 players (state is checked every fifth tick) and the
level of every song and effect. No display or sound card is needed. The bot games take about 15
seconds; `go test ./sim -run Bots -v` prints how far the bots got.

Not tested on hardware: gamepads, real sound output, the Windows build, and frame rate on a real
graphics card.
