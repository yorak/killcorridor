# Tappojoulu (PC, Linux and Windows)

One-screen co-op for 1–6 Santas, based on the [C64 Christmas edition](../c64-tappojoulu/): same
theme, monsters and songs, on a larger map, with lit and very bloody graphics.

![Title, the sleigh in the middle, spikes, and nights 1 and 3](release/screenshots.jpg)

![Palisades with one gap, spikes in it, lights on walls and spruces](release/corridor.jpg)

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
| `-host` | Open a room for other couches at once |
| `-join CODE` | Join a room at once |
| `-relays LIST` | Other MQTT brokers than the built-in ones, comma-separated, as `tls://host:port` or `tcp://host:port`. The same list on every couch |

## Several couches

Up to six Santas in all, on any number of couches with any number of players each.

1. One couch presses **F2** on the title screen (or F1 / Select, *Open a room*) and gets a six-character code.
2. The others press **F3** (or *Join another couch*) and type it. With a pad: up and down turn the letter, right adds one.
3. Everybody starts to sing, and any ready button begins the game.

There is nothing to set up in the router. New couches can join in the middle of a game, and one that loses its connection
continues where the others are when it gets back. If it stays away for 10 seconds, whoever joins next gets its Santas.
Any couch can pause. All need the same version of the game. If the host quits, the game is over.

**How they find each other.** All of these are tried at once, and the best that works is used, also if that changes during the game:

| Route | Works when |
|---|---|
| Local network | Both are in the same one, also without internet |
| Direct, UDP hole punching | Most home routers. A STUN server of Google or Cloudflare tells each couch its public address |
| Relay | Always, as long as our own MQTT broker or one of three free public ones (HiveMQ, EMQX, Mosquitto) is up. Slower |

The title and pause screens tell which it is, and the round trip time. If all brokers are down, the host can forward UDP port 24120 and
the others join with `CODE@ADDRESS`. Windows may ask about the firewall: allow it for a direct route, though the
relay works without. Everything sent is encrypted with a key made of the room code. The other couches see your IP address, the brokers and STUN servers too.

**Lag.** The host's world is the true one. Guests see their own Santas react at once, because their game runs ahead on a guess and is
corrected when the truth arrives. The host never waits for a slow couch. The short freeze at big explosions is left out in shared games.

## Controls

Made for PS3 and Xbox pads. In the lobby, press R2 or the bottom face button to *start to sing*: your
Santa joins the choir and the game. Start begins the first day. New players can also join mid-game.

| | Pad (PS / Xbox) | WASD + mouse | Arrows / numpad | IJKL |
|---|---|---|---|---|
| Move, aim | Sticks | WASD, mouse | Arrows | IJKL |
| Gun | R2 / RT | Space, left button | Right Ctrl, 0 | B |
| Other gun. Hold: take, trade or drop | R1 / RB | 1, wheel | Insert, 8 | O |
| Tool | L2 / LT | X, right button. Bauble: Q | Home, 7. Bauble: Enter, 2 | Y. Bauble: G |
| Other tool. Hold: take, trade or drop | L1 / LB | 2 | Numpad /, Pause | 8 |
| Reload | Wiggle the aim stick | R, or shake the mouse | Backslash, Numpad + | Comma |
| Dig, take, place, swap the weapon in hand | □ / X | E | Right Shift, 1 | H |
| Dash, tackle | ✕ / A | Shift | End, 4 | N |
| Rage, when the bar is full | ○ / B | F | Page Down, 5 | M |
| Kneel (hold) | △ / Y | C | Page Up, 6 | U |
| Ho ho ho | L3 | Z | Backspace, 3 | T |
| Wipe your face | R3 | V | 9 | 7 |
| Ready | Start | Tab | Delete, Enter | 6 |

The game shows what □ would do right now next to your Santa. Taking and placing are quick presses, a hole is
filled in only by holding □ down. Pressing it on a weapon takes that, in exchange for the one in your hand if
both slots are full.

Without a second stick or a mouse you aim where you walk, and holding fire locks the aim; hammering the fire
button reloads. Esc, P or Select/Back pauses. F10 returns to the title screen. A pad unknown to the game is read as a PS3 one.

**Settings** (F1 or Select on the title screen, also in the pause): hints, music, effects, full screen. They are
kept in `tappojoulu/settings.json` in the user's configuration directory. Hints use the names of the buttons on
your own device and each is given twice at most.

### Setting up controllers on Linux

The game reads `/dev/input/event*` itself and needs no configuration or mapping file. Pads can be plugged in
while it runs. Each pad joins when its player presses R2 or the bottom face button in the lobby.

| Pad | Setup |
|---|---|
| PS3, USB | Plug it in and press the PS button. The kernel driver is `hid_sony`. The simplest and safest choice |
| PS3, Bluetooth | Needs BlueZ with its `sixaxis` plugin. Connect by USB, allow the pad when the desktop or `bluetoothctl` asks, unplug, press PS. Recent BlueZ may refuse it until `ClassicBondedOnly=false` is set in `/etc/bluetooth/input.conf` and the `bluetooth` service restarted; that weakens Bluetooth security for the whole machine, so prefer USB |
| Xbox, USB | Plug it in. The kernel driver is `xpad` |
| Xbox, Bluetooth | Pair it like any other device. The Xbox wireless USB dongle needs a separate driver such as `xone` |

If a pad does nothing:

1. `cat /proc/bus/input/devices` should list it. If not, it is the cable (some only charge), the pairing or
   the driver.
2. `sudo evtest` should show its buttons and sticks moving.
3. If only root sees events, your user cannot read the device. Log in at the desktop rather than over SSH, or
   install the distribution's udev rules for game devices (`steam-devices` or `game-devices-udev`).
4. No rumble but otherwise fine: the device is readable but not writable. The same udev rules help.
5. Close Steam: its controller support can add a second, virtual pad.

This has not been tried with real pads. If the buttons are mixed up, the mapping is in `input.go`.

**The Santas** differ in build and voice, not in strength: Dime-a-Dozen, Beanpole, Shortbread, Plum
Pudding, Brother Bulk (a broad-shouldered monk) and Big Bottom. The ring at their feet shows whose is
whose.

**Moves**

| Move | Good for | Catch |
|---|---|---|
| Dash | Leaps over pits and spikes, three cells for sure; puts out flames | You may land in the next one |
| Dash with □ held, by day | Digs a trench in one go | You are at the other end of it |
| Tackle: dash into somebody | Sends monsters onto spikes and lit fuses flying | Friends fly as well, at night |
| Kneel | No spread, deeper penetration, no kick from the minigun | You creep at half speed |
| Climb | Walk at a rock: quickly over a kneeling friend, slowly alone. You shoot over everything | A crowd climbs after you |
| Rage | Five seconds of endless, wilder fire | Friends in the way |
| Ho ho ho | Monsters nearby leave the tree and come for you | They come for you |
| Wipe | Blood in your eyes spoils your aim | Takes half a second |

## How to play

Keep the big Christmas tree in the middle standing. The horde wants it more than it wants you, and
comes along the routes marked by day. The game ends when the tree falls or every Santa is dead.

**Day.** Santa parks his sleigh in the middle, and you fetch things from it one at a time. When everybody is
ready, the next stage begins at once.

| Stage | From the sleigh | Use |
|---|---|---|
| 1 Dig | A shovel each | Dig pits and trenches, clear rocks, fill holes with snow |
| 2 Spikes | 3 per load | Only into a pit |
| 3 Palisades | 4 per load | Walls. The horde goes round them, so you decide where it walks. One placed on the hurt tree repairs it |
| 4 Lights | 1 per load | Onto a spruce, a rock or a palisade. Monsters passing within seven cells gather round it, fiddle with the bulbs for four seconds, and it blows up. Shoot it earlier if the party is big enough |
| 5 Presents | Santa throws them and leaves | Walk into one and tear it open: a gun or a tool, sometimes two, sometimes a stowaway elf or lights that are already sizzling |

The first two days are longer and the first two nights small, to leave time for planning. At nightfall weapons,
loads and litter left on the ground vanish. The blood stays.

- Spruces stay where they are and none grow back, so every blast spends one. Unlit ones are dark; a lit
  one can be seen across the map at night.
- Bundles are carried in both hands. Fire drops one, except lights, which it throws.
- By day, □ also takes a placed piece back.
- Red dots show the horde's routes. A yellow cross marks a block it would rather break.

**The kill corridor.** In the open the horde spreads out and walks round pits and spikes. Palisades leave it
no choice:

1. Close a square around the tree with palisades and leave one gap.
2. Line the way to the gap with palisades, a few cells long. Now the horde comes in single file.
3. Dig pits between the walls and put spikes in them, the outermost first, so that you end up inside.
   A dash leaps over three cells for sure; the fourth is a gamble.
4. Shoot down the queue from inside: bullets go through several monsters. Stand on different sides of
   the mouth, so that all of you hit the same spot without hitting each other.
5. A lit spruce near the mouth gathers those who are still waiting.

- Leave the gap open. If there is no way round, they chew through the wall.
- One hole is enough for the whole horde. Your own bullets, fire and explosions make most of them.
- Do not let the queue jam: five or more monsters pressed against a rock climb over it on each
  other's backs.

**Weapons.** You start with a pistol, a shovel and baubles. Each hand has room for two; hold the
shoulder button to trade with what lies on the ground.

| Gun | Together with |
|---|---|
| Pistol | Never runs out |
| Rifle | A queue: goes through several monsters |
| Shotgun | Pits: shoves them in |
| Flamethrower | Leaf blower. Burns your walls too |
| Rockets | Anything, roughly in that direction |
| Nail gun | Pins monsters in a pit or a corridor. Mends palisades |
| Freezer | Stops the queue; the frozen take triple damage. Turns water to ice, puts out fires and fuses |
| Candy hook | Drags monsters over the spikes, friends out of trouble, and you to a wall |
| Spark lights | A tight queue: jumps from monster to monster, and to Santas too close. Strongest in water |
| Minigun | A kneeling Santa. Otherwise it pushes you backwards |

| Tool | Together with |
|---|---|
| Shovel | Knocks back, digs by day |
| Baubles | To throw. Two more every morning |
| Chainsaw | The mouth of the corridor; every kill refuels it. Fells trees and palisades, sets off lights |
| Jackhammer | Opens pits at night too, right under their feet. Cracks ice and rock |
| Leaf blower | Blows monsters onto spikes, sizzling lights back, and fire onwards |

**Night.** No digging without a jackhammer, but you can still carry and place.

- **Friendly fire is always on.** Explosions hurt everyone, the thrower included.
- **Bullets destroy** palisades, slowly (about 60 hits), and set off lit spruces. Four explosions break a
  palisade. Spikes lie below the line of fire: they wear out in use, and explosions wear them faster.
- **Suits get bloody** from wounds and close kills. Wading through an ice hole washes them.

**Things that go wrong**

| Hazard | What happens |
|---|---|
| Spikes | Santas fall on them too: 34 hp and stuck for a moment |
| Explosions, shotgun, boss | Throw everybody nearby, often into the pit you just dug |
| Lights | A hit or a fire lights the fuse, also when they are in your hands. Throw them.  |
| Fire | Burns down trees and chars palisades: a third of one goes each time. Burning monsters run faster and spread it. Water puts a Santa out |
| Ice | You slide. Digging or blowing it up opens a hole |
| Hell gates | Standing on one at night burns and throws you off |

**It gets worse.** Elves come from night 2, snowmen from night 3, trolls from night 4. From night 3 a dark sleigh
bombs you with sizzling lights, and some of Santa's own deliveries arrive already burning. From night
4 some nights have a blizzard that pushes everybody around, and every fourth night brings the Grand
Krampus. A palisade in the way of his charge leaves him seeing stars. Snow covers most of the blood each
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
| `hud.go`, `hints.go`, `settings.go` | HUD, title, pause, advice, settings |
| `sim/day.go` | The sleigh and the stages of the day |
| `tools/render/` | Models all sprites as distance fields and ray-marches them into `assets/*.png`. Run `go run ./tools/render assets` after changing a model (under 2 minutes) |
| `assets/fonts/` | Bebas Neue and Creepster, SIL Open Font License |
| `sim/rules.go` | The numbers of the core loop, before and after tuning |
| `tools/quality/` | Plays, scores and tunes the game, and plots how it developed |
| `input.go`, `main.go` | Devices, title screen, game loop |
| `online.go` | Rooms: code entry, who sits where, what guests see |
| `session/` | One game on several couches: the host's input log, and the guests' guesses and corrections |
| `link/` | Connects couches by a room code: UDP hole punching, STUN, MQTT relay, encryption |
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

**How it developed.** Ten stages of the rules, replayed with today's bots in the same 15 worlds with 3–6
players (60 sessions per stage). Data: `tools/quality/history.json`, drawn by `tools/quality/plot.py`.

![Quality measures by stage](release/quality.png)

| | Start | Now |
|---|---|---|
| Score | 0.522 ± 0.005 | 0.531 ± 0.009: no clear difference |
| Browne & Maire half | 0.371 ± 0.017 | 0.333 ± 0.011 |
| Run-and-gun half | 0.673 ± 0.009 | 0.730 ± 0.007 |
| Kill variety | 0.45 | 0.81 |
| Night spent dead | 29% | 15% |
| Damage to Santas done by the horde | 8% | 43% |
| Minutes with 3 / 4 / 5 / 6 players | 15 / 18 / 16 / 24 | 10 / 11 / 14 / 11 |

An earlier version of this file claimed a gain from 0.546 to 0.575 for stage 6. With the present, better
bots that gain is not there (0.527).

Those stages were played before the first playtest with people. The rules after it, with the day in stages,
score 0.554 with bots that have learned them (genre half 0.705, Browne & Maire half 0.403); the rules just before it
scored 0.535 (0.735 and 0.336). Uncertainty went from -0.32 to -0.19. The bots changed too, so not all of that is the
rules' doing.

**Strategies**, nights that expert bots last, 48 new worlds per number, standard error in brackets:

| | 3 players | 4 players | 6 players |
|---|---|---|---|
| Gun only | 4.6 (0.2) | 5.0 (0.1) | 6.1 (0.2) |
| Pits | 4.6 (0.2) | 5.3 (0.2) | 7.9 (0.4) |
| Palisades and pits | 4.8 (0.3) | 7.1 (0.6) | 8.3 (0.5) |
| Pits and lights | 4.8 (0.3) | 6.3 (0.4) | 8.5 (0.5) |
| Palisades, pits and lights | 5.7 (0.4) | 6.7 (0.5) | 9.9 (0.6) |

**Skill**, nights with everything allowed, 48 worlds:

| Bots | 1 player | 2 | 3 | 4 | 6 |
|---|---|---|---|---|---|
| Beginners | 1.3 | 1.8 | 2.1 | 2.1 | 1.8 |
| Average | 2.1 | 3.3 | 4.4 | 4.4 | 4.5 |

- The first two nights were tuned on the beginners. Most of what killed them was their own spikes, fire and friends,
  so accidents do half the damage until night 2 and three quarters during it.
- Of the average teams of 3-6, 2 in 144 lost the first two nights. Of the beginners, 44 in 144 did.

**Limits**

- Bots are not people. They talk to nobody, finish the stages of a day faster, and fun is not measured.
- Uncertainty is still negative: many nights are decided before they end.
- A single player lasts about six minutes. The rules are tuned for 3–6.

## Tests

```sh
go test ./...
```

They cover the rules (also that palisades drive the horde onto spikes it would otherwise walk round), full bot games with 1–6 players (state is checked every fifth tick) and the
level of every song and effect. No display or sound card is needed. The bot games take about 15
seconds; `go test ./sim -run Bots -v` prints how far the bots got.

Shared games are played by bots over a simulated bad network (`session/`), where every guest must have the same truth as the host,
and rooms are opened over real sockets with a small broker of our own (`link/`). Hole punching was tried by hand between two
simulated home routers. The brokers and STUN servers on the internet have not been tried from the development machine, which cannot reach them.

Not tested on hardware: gamepads, real sound output, the Windows build, and frame rate on a real
graphics card.
