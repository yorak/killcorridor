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

Made for PS3 and Xbox pads. In the lobby, press R2 or the bottom face button to *start to sing*: your
Santa joins the choir and the game. Start begins the first day. New players can also join mid-game.

| | Pad (PS / Xbox) | WASD + mouse | Arrows / numpad | IJKL |
|---|---|---|---|---|
| Move, aim | Sticks | WASD, mouse | Arrows | IJKL |
| Gun | R2 / RT | Space, left button | Right Ctrl, 0 | B |
| Swap guns. Hold: take, trade or drop | R1 / RB | 1, wheel | Insert, 8 | O |
| Tool | L2 / LT | X, right button. Bauble: Q | Home, 7. Bauble: Enter, 2 | Y. Bauble: G |
| Swap tools. Hold: take, trade or drop | L1 / LB | 2 | Numpad /, Pause | 8 |
| Reload an empty gun | Hold R2, aim stick up, then down | Hold fire, mouse or W then S | Hold fire, up then down | Hold B, I then K |
| Pick up, place, dig | □ / X | E | Right Shift, 1 | H |
| Dash, tackle | ✕ / A | Shift | End, 4 | N |
| Rage, when the bar is full | ○ / B | F | Page Down, 5 | M |
| Kneel (hold) | △ / Y | C | Page Up, 6 | U |
| Ho ho ho | L3 | R | Backspace, 3 | T |
| Wipe your face | R3 | V | 9 | 7 |
| Ready | Start | Tab | Delete, Enter | 6 |

Without a second stick or a mouse you aim where you walk, and holding fire locks the aim. Esc, P or
Select/Back pauses. F10 returns to the title screen. A pad unknown to the game is read as a PS3 one.

**The Santas** differ in build and voice, not in strength: Dime-a-Dozen, Beanpole, Shortbread, Plum
Pudding, Brother Bulk (a broad-shouldered monk) and Big Bottom. The ring at their feet shows whose is
whose.

**Moves**

| Move | Good for | Catch |
|---|---|---|
| Dash | Leaps over pits and spikes, puts out flames | You may land in the next one |
| Tackle: dash into somebody | Sends monsters onto spikes and lit fuses flying | Friends fly as well |
| Kneel | No spread, deeper penetration, no kick from the minigun | You cannot move |
| Boost | Walk at a crate while a friend kneels beside you: you climb it and shoot over everything | Monsters climb after you in a couple of seconds, and crates break |
| Rage | Five seconds of endless, wilder fire | Friends in the way |
| Ho ho ho | Monsters nearby leave the tree and come for you | They come for you |
| Wipe | Blood in your eyes spoils your aim | Takes half a second |

## How to play

Keep the big Christmas tree in the middle standing. The horde wants it more than it wants you, and
comes along the route marked by day. The game ends when the tree falls or every Santa is dead.

**Day.** Dig pits and clear rocks. Then Santa's sleigh flies over and drops its load. When everyone
is ready, the sleigh comes at once; when everyone is ready again, the night starts.

| Load | Use |
|---|---|
| Crates, 4 | Walls. The horde goes round them, so you decide where it walks. A crate placed on the hurt tree repairs it |
| Spikes, 3 | Only into a pit, so dig first |
| Christmas lights | Only onto a spruce. Monsters passing within seven cells gather round it, fiddle with the bulbs for four seconds, and it blows up. Shoot it earlier if the party is big enough |
| Big present | Walk into it and tear it open: a gun or a tool, sometimes two, sometimes a stowaway elf or lights that are already sizzling |

- Spruces stay where they are and none grow back, so every blast spends one. Unlit ones are dark; a lit
  one can be seen across the map at night.
- Bundles are carried in both hands. Fire drops one, except lights, which it throws.
- By day, the dig button also takes a placed piece back and refills a pit.
- Red dots show the horde's route. A yellow cross marks a block it would rather break.

**The kill corridor.** Two walls of crates with the route between them:

- Monsters in a narrow place take three times the damage, and three times again in a pit. Shoot along
  the corridor, not at its walls.
- Leave it open. A closed wall gets chewed through.
- Do not let the queue jam: five or more monsters pressed against a crate climb over it on each
  other's backs.

**Weapons.** You start with a pistol, a shovel and baubles. Each hand has room for two; hold the
shoulder button to trade with what lies on the ground.

| Gun | Together with |
|---|---|
| Pistol | Never runs out |
| Rifle | Corridors: goes through several monsters |
| Shotgun | Pits: shoves them in |
| Flamethrower | Leaf blower. Burns your walls too |
| Rockets | Anything, roughly in that direction |
| Nail gun | Pins monsters in a pit or a corridor. Mends crates |
| Freezer | Stops the queue; the frozen take triple damage. Turns water to ice, puts out fires and fuses |
| Candy hook | Drags monsters over the spikes, friends out of trouble, and you to a wall |
| Spark lights | A tight queue: jumps from monster to monster, and to Santas too close. Strongest in water |
| Minigun | A kneeling Santa. Otherwise it pushes you backwards |

| Tool | Together with |
|---|---|
| Shovel | Knocks back, digs by day |
| Baubles | To throw. Two more every morning |
| Chainsaw | The mouth of the corridor; every kill refuels it. Fells trees and crates, sets off lights |
| Jackhammer | Opens pits at night too, right under their feet. Cracks ice and rock |
| Leaf blower | Blows monsters onto spikes, sizzling lights back, and fire onwards |

**Night.** No digging without a jackhammer, but you can still carry and place.

- **Friendly fire is always on.** Explosions hurt everyone, the thrower included.
- **Bullets destroy** crates, slowly, and set off lit spruces. Spikes lie below the line of fire: they
  wear out in use and explosions destroy them.
- **Suits get bloody** from wounds and close kills. Wading through an ice hole washes them.

**Things that go wrong**

| Hazard | What happens |
|---|---|
| Spikes | Santas fall on them too: 34 hp and stuck for a moment |
| Explosions, shotgun, boss | Throw everybody nearby, often into the pit you just dug |
| Lights | A hit or a fire lights the fuse, also when they are in your hands. Throw them. Those left lying about at dusk light themselves |
| Fire | Burns down crates and trees, and burning monsters run faster and spread it. Water puts a Santa out |
| Ice | You slide. Digging or blowing it up opens a hole |
| Hell gates | Standing on one at night burns and throws you off |

**It gets worse.** Elves and snowmen from night 2, trolls from night 3. From night 3 a dark sleigh
bombs you with sizzling lights, and some of Santa's own deliveries arrive already burning. From night
4 some nights have a blizzard that pushes everybody around, and every fourth night brings the Grand
Krampus. A crate in the way of his charge leaves him seeing stars. Snow covers most of the blood each
morning.

**Dead Santas** become ghosts that steer part of the horde, marked with their colour:

| Button | Ghost action |
|---|---|
| Fire | Plant a flag. The squad takes the cheapest route there, then attacks |
| Dig | Remove the flag, attack at once |
| Bauble | Swap the squad for the monsters closest to the cursor |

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
