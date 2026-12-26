# Tappojoulu (PC, Linux and Windows)

One-screen co-op for 1–6 Santas, based on the [C64 Christmas edition](../c64-tappojoulu/): same
theme, monsters and songs, on a larger map, with lit and very bloody graphics.

![Title, building by day, and night 2 at the kill corridor](release/screenshots.jpg)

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

Made for PS3 and Xbox pads. Press R2 or the bottom face button to join, Start to begin. New players
can also join mid-game.

| | Pad (PS / Xbox) | WASD + mouse | Arrows / numpad | IJKL |
|---|---|---|---|---|
| Move, aim | Sticks | WASD, mouse | Arrows | IJKL |
| Primary weapon | R2 / RT | Space, left button | Right Ctrl, 0 | B |
| Next primary: rifle, shotgun, flamethrower, rockets | R1 / RB | 1, wheel | Insert, 8 | O |
| Secondary: shovel or baubles | L2 / LT | X, right button. Bauble: Q | Home, 7. Bauble: Enter, 2 | Y. Bauble: G |
| Next secondary | L1 / LB | | | |
| Pick up, place, dig | □ / X | E | Right Shift, 1 | H |
| Dash | ✕ / A | Shift | End, 4 | N |
| Shove | ○ / B | F | Page Down, 5 | M |
| Kneel (hold) | △ / Y | C | Page Up, 6 | U |
| Ho ho ho | L3 | R | Backspace, 3 | T |
| Wipe your face | R3 | V | 9 | 7 |
| Ready | Start | Tab | Delete, Enter | 6 |

Without a second stick or a mouse you aim where you walk, and holding fire locks the aim. Esc, P or
Select/Back pauses. F10 returns to the title screen. A pad unknown to the game is read as a PS3 one.

**Moves**

| Move | Good for | Catch |
|---|---|---|
| Shovel | Knocks a monster back a cell, digs by day | Also hits friends |
| Dash | Leaps over pits and spikes, puts out flames | You may land in the next one |
| Shove | Sends monsters onto spikes, kicks lit parcels away | Friends fly as well |
| Kneel | No spread, deeper penetration, cooler rifle | You cannot move |
| Boost | Walk at a crate while a friend kneels beside you: you climb it and shoot over everything | Monsters climb after you in a couple of seconds, and crates break |
| Ho ho ho | Monsters nearby leave the tree and come for you. With full anger it is also the rage | They come for you |
| Wipe | Blood in your eyes spoils your aim | Takes half a second |

## How to play

Keep the big Christmas tree in the middle standing. The horde wants it more than it wants you, and
comes along the route marked by day. The game ends when the tree falls or every Santa is dead.

**Day.** Dig pits and clear rocks and trees. Then Santa's sleigh flies over and drops bundles. Pick
one up, carry it and place it piece by piece. When everyone is ready, the sleigh comes at once;
when everyone is ready again, the night starts.

| Bundle | Pieces | Use |
|---|---|---|
| Wooden crates | 4 | Hold the horde up; monsters busy with a crate take double damage. Rifle bullets go through, wearing the crate down. A crate placed next to the tree when it is hurt repairs it |
| Spikes | 3 | Only into a pit, so dig first |
| Exploding parcel | 1 | The horde cannot resist a present: it gathers round, unwraps it for four seconds and blows up. Shoot it earlier if the party is big enough. A blast tears nearby parcels open too |
| Special weapon | 1 | Walk over it to take it. When the ammo runs out you are back to the rifle |

- You cannot shoot while carrying. Fire drops the bundle, except a parcel, which it throws.
- By day, the dig button also takes a placed piece back and refills a pit.
- Red dots show the horde's route. A yellow cross marks a block it would rather break.

**Night.** No digging, but you can still carry and place.

- **Friendly fire is always on.** Bullets hurt other Santas. Explosions hurt everyone, the thrower
  included.
- **Bullets destroy** crates, slowly, and parcels. Spikes lie below the line of fire: they wear out in use
  and explosions destroy them.
- **Suits get bloody** from wounds and close kills. Wading through an ice hole washes them.

**Things that go wrong**

| Hazard | What happens |
|---|---|
| Spikes | Santas fall on them too: 34 hp and stuck for a moment |
| Explosions, shotgun, boss | Throw everybody nearby, often into the pit you just dug |
| Parcels | A hit or a fire lights the fuse, also when it is in your hands. Throw it. Parcels left lying about at dusk light themselves |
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
Suurkrampus. A crate in the way of his charge leaves him seeing stars, and a placed parcel takes a
sixth of his health. Snow covers most of the blood each morning.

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
| `sim/rules.go` | The numbers of the core loop, before and after tuning |
| `tools/quality/` | Plays, scores and tunes the game |
| `input.go`, `main.go` | Devices, title screen, game loop |
| `tools/gen.py` | Converts the C64 `music.py` data into `data_gen.go` |

## Measuring the game

`tools/quality` lets bots play whole sessions and scores them. Half the score is seven criteria after
C. Browne and F. Maire, "Evolutionary Game Design" (completion, duration, uncertainty, drama, lead
change, permanence, killer moves). The other half is six of our own for co-op run-and-gun: action,
time alive, shared glory, escalation, close shaves, kill variety.

```sh
go run ./tools/quality -from baseline -set default -n 25 -m 1   # the scores
go run ./tools/quality -skip -set default -n 1 -m 24            # what each tool and team style is worth
go run ./tools/quality -skip -set "Bite=4 TreeHP=400"           # try other numbers, see sim/rules.go
go run ./tools/quality -evolve 60 -n 7                          # let a (1+1)-ES search for them
```

**How the criteria were adapted.** A night is a contest between Santas and horde, two seconds are a
move, and the evaluator is a logistic regression for winning the night, fitted on the bots' games.
The weights are read off a figure in the paper, and the genre criteria weigh the same.

**Result**, 100 sessions each with 3–6 bots in worlds not used for tuning:

| | Old rules | Now |
|---|---|---|
| Score | 0.546 | 0.575 (gain 95% CI +0.019…+0.039) |
| Paper / genre half | 0.395 / 0.696 | 0.408 / 0.742 |
| A monster nearby, share of the night | 47% | 62% |
| Night spent dead | 24% | 15% |
| Damage to Santas done by the horde | 8% | 32% |
| Minutes with 3 / 4 / 5 / 6 players | 10 / 12 / 11 / 11 | 9 / 15 / 13 / 15 |

**Strategies**, four expert bots, 24 worlds per plan. Nights they last:

| | Old rules | Now |
|---|---|---|
| Rifle only | 16.6 | 3.9 |
| Rifle, crates, pits with spikes and parcels | 15.1 | 5.6 |
| What pits / crates / parcels add on average | −8 / −3 / +2% | +25 / +4 / +3% |
| Without minding the line of fire | 11.6 | 4.4 |
| One of the four missing | 12.3 | 3.9 |

**What helped**

| Change | Why |
|---|---|
| The horde wants the tree, not you | Before, running in circles with a rifle beat any building |
| It keeps to the route marked by day | Digging there pays off |
| Presents draw a crowd | Parcels used to kill less than one monster each |
| A blast hurts the tree once, not once per cell | Half the damage to the tree was the Santas' own |
| The rifle overheats sooner | Leaves work for the traps |
| Wave size answers to the last night | Three beginners and six experts both stay busy |

**What did not**

- 60 generations of the ES gave numbers that were no better in new worlds (+0.001), so they are not used.
- Bigger explosions alone changed nothing.

**Limits**

- Bots are not people. They talk to nobody, and fun is not measured.
- Uncertainty is still slightly negative: many nights are decided before they end.
- Pits matter much more than crates and parcels, and the tools add up to less than their sum.
- One or two players last only about four minutes. The rules are tuned for 3–6.

## Tests

```sh
go test ./...
```

They cover the rules, full bot games with 1–6 players (state is checked every fifth tick) and the
level of every song and effect. No display or sound card is needed. The bot games take about 15
seconds; `go test ./sim -run Bots -v` prints how far the bots got.

Not tested on hardware: gamepads, real sound output, the Windows build, and frame rate on a real
graphics card.
