# Tappojoulu (PC, Linux and Windows)

One-screen co-op for 1–6 Santas, based on the [C64 Christmas edition](../c64-tappojoulu/): same
theme and monsters, on a larger map, with lit and very bloody graphics.

![Title, shovels in the sleigh, spikes, a castle, night 3, and long walls](release/screenshots.jpg)

![Long walls from boulder to boulder, a hole with spikes in each](release/corridor.jpg)

## Run

Download the game from the [releases page](https://github.com/yorak/killcorridor/releases).

- **Linux:** unpack `tappojoulu-linux-x64.tar.gz` and run `./tappojoulu`. Needs glibc 2.34
  or newer, X11 (or XWayland) and OpenGL. Sound uses PulseAudio/PipeWire or ALSA.
- **Windows:** unpack `tappojoulu-windows-x64.zip` and run `tappojoulu.exe`.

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

1. One couch presses **F2** or **□ / X** on the title screen and gets a six-character code.
2. The others press **F3** or **△ / Y** and type it. With a pad: up and down turn the letter, right adds one.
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
corrected when the truth arrives. Wounds, damage to the tree and the shots of
other couches are shown only when they are certain. The host never waits for a slow couch. The short freeze at big explosions is left out in shared games.

## Controls

Made for PS3 and Xbox pads. In the lobby, press R2 or the bottom face button to *start to sing*: your
Santa joins the choir and the game. Start begins the first day. New players can also join mid-game.

| | Pad (PS / Xbox) | WASD + mouse | Arrows / numpad | IJKL |
|---|---|---|---|---|
| Move, aim | Sticks | WASD, mouse | Arrows | IJKL |
| Gun. By day the shovel | R2 / RT | Space, left button | Right Ctrl, 0 | B |
| Pistol or the other gun. Hold: drop the other one | R1 / RB | 1, wheel | Insert, 8 | O |
| Melee | L2 / LT | X, right button. Bauble: Q | Home, 7. Bauble: Enter, 2 | Y. Bauble: G |
| Teeth or the other melee weapon. Hold: drop the other one | L1 / LB | 2 | Numpad /, Pause | 8 |
| Reload | Wiggle the aim stick | R, or shake the mouse | Backslash, Numpad + | Comma |
| Take and place, also snow. At night: swap a weapon, throw a bauble | □ / X | E | Right Shift, 1 | H |
| Dash, tackle | ✕ / A | Shift | End, 4 | N |
| Rage, when the bar is full | ○ / B | F | Page Down, 5 | M |
| Kneel (hold). Get into the mecha and out | △ / Y | C | Page Up, 6 | U |
| Ho ho ho | L3 | Z | Backspace, 3 | T |
| Wipe your face | R3 | V | 9 | 7 |
| Ready | Start | Tab | Delete, Enter | 6 |

By day □ also fills a pit or a hole in the ice with snow, at any stage, with the shovel or with empty hands (slower). Hold it and
walk to fill a whole trench or lake. A ghost in your colour shows
where the thing you carry would go, and the thing in the sleigh that you would get is tinted the same way.

Besides the pistol and your teeth you can carry **one gun and one melee weapon**. Walk over a weapon to take it if that hand has
none yet, or to get its ammunition if you have the same. Otherwise the game asks: `SQUARE: TAKE MINIGUN, LEAVE SHOTGUN`, and the old one
stays on the ground for a friend, with the ammunition it has left. A dropped one lands a few steps ahead. The panel shows what is in each
hand, and the other one smaller beside it.

Without a second stick or a mouse you aim where you walk, and holding fire locks the aim; hammering the fire
button reloads. Esc, P or Select/Back pauses. F10 returns to the title screen. A pad unknown to the game is read as a PS3 one.

**No keyboard needed.** On the title screen Select/Back opens the settings, where you can also quit; □ / X opens a room, △ / Y
joins one, and ○ / B steps out again. In the pause, Select/Back has the settings and the way back to the title screen.

**Settings** (F1 or Select on the title screen, also in the pause): hints, music, effects, full screen. They are
kept in `tappojoulu/settings.json` in the user's configuration directory. Hints use the names of the buttons on
your own device and stop after a few seconds of practice.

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

Xbox and PS3 pads have been played with on Windows 11, but not on Linux. If the buttons are mixed up, the mapping is in `input.go`.

**The Santas** differ in build and voice, not in strength: Dime-a-Dozen, Beanpole, Shortbread, Plum
Pudding, Brother Bulk (a broad-shouldered monk) and Big Bottom. The ring at their feet shows whose is
whose.

**Moves**

| Move | Good for | Catch |
|---|---|---|
| Dash | Leaps over pits and spikes, three cells for sure; puts out flames | You may land in the next one |
| Dash with the trigger held, by day | Digs a trench in one go | You are at the other end of it |
| Tackle: dash into somebody | Sends monsters onto spikes and lit fuses flying | Friends fly as well, at night |
| Kneel | No spread, deeper penetration, no kick from the minigun | You creep at half speed |
| Climb | Walk at a rock: quickly over a kneeling friend, slowly alone. You shoot over everything | So does the horde, given a few seconds |
| Rage | Five seconds of endless, wilder fire | Friends in the way |
| Ho ho ho | Monsters nearby leave the tree and come for you | They come for you |
| Wipe | Blood in your eyes spoils your aim | Takes half a second |

## How to play

Keep the big Christmas tree in the middle standing. The horde wants it more than it wants you, and
comes along the routes marked by day. The game ends when the tree falls or every Santa is dead.

**Day.** Weapons are put away until the presents. Santa parks his sleigh by the tree with a row of things in it, one for each player,
and you carry them off one at a time. Where one was taken, another appears in a second, until they run out. When
everybody is ready, the next stage begins at once.

The sleigh lands south of the tree and smashes the spruces and walls it hits, but glides over pits and spikes; rocks never lie there. Nothing can be built where it stands
until it leaves. While building, the trigger also knocks down walls and spruces with empty hands, so nobody is walled in.
Nothing breaks a rock.

| Stage | From the sleigh | Use |
|---|---|---|
| 1 Dig | A shovel each | Dig pits and trenches, fill holes with snow |
| 2 Walls | One palisade at a time | The horde goes round them, so you decide where it walks. One placed on the hurt tree repairs it |
| 3 Spikes | One set at a time: four a day for one player, two more for each other | Only into a pit. One set wounds, two or more kill, trolls take at least five. A set is worn out after twelve stabs |
| 4 Lights | One string at a time | Onto a spruce, a rock or a palisade. Monsters passing within seven cells gather round it, fiddle with the bulbs for four seconds, and it blows up. Shoot it earlier if the party is big enough |
| 5 Presents | Santa throws them and leaves | Walk into one and tear it open: a gun or a tool, sometimes two, sometimes a stowaway elf, rarely lights that are already sizzling |

The first two days are longer and the first two nights small, to leave time for planning. A day lasts at most a minute and a half, the first about two minutes. The guns come out again with the
presents and work at once, also on friends. At nightfall the shovel goes away, and so does every weapon and all litter left on the ground. The blood stays.

- Spruces stay where they are and none grow back, so every blast spends one. Unlit ones are dark; a lit
  one can be seen across the map at night.
- Lights that sizzle in your hands go off in four seconds: fire or □ throws them, about seven cells the way you aim. From the
  fourth day on one in 25 from the sleigh is like that. Everything else goes back into the sleigh.
- What you hold stays in your hands when Santa brings the next goods, until you place it or night falls. Whoever
  picks up something else tosses the shovel far away onto the snow, where □ picks it up again until nightfall. If nothing but walls is around, it vanishes.
- With empty hands, □ also takes a placed piece back.
- Red dots show the horde's routes. A yellow cross marks a block it would rather break.

**Five plans that work.** Average bots last 60% more nights with them than with guns alone when playing solo and 20% in pairs, but no longer in teams of three or more:

- **Castle:** a square of palisades round the tree with one way in, over the spikes. See below.
- **Hedgehog:** a small closed ring, and spiked pits in front of it. They have to stand in them to chew.
- **Ambush:** pits, palisades and lights right in front of the gates, and the guns behind them.
- **Rovers:** no walls, pits all over the field, and nobody stands still.
- **Long walls:** from boulder to boulder across the way of the horde, with a single hole in each, spiked, and all guns on it. If
  the gates are far apart, each side gets its own wall and the team splits up.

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
- Spikes hold a monster half as long again as an empty pit, and whoever gets out limps: a quarter slower for each stab, down to
  half speed. Those who die on them stay there, and every body halves what the spikes do to the next one. Under three
  bodies they are no better than an empty pit. The bodies stay from night to night until somebody next to them hacks them to pieces, a blow for each:
  with the trigger while building, with the shovel in the left hand at night.
- One hole is enough for the whole horde. Your own bullets, fire and explosions make most of them.
- Rocks and walls only slow them down. Climbing a rock takes a monster four seconds, so the horde prefers a detour of up to
  about 60 cells. But when five or more are jammed against a rock or palisade, they trample their weakest, three of them
  to death, and the rest walk up over the bodies.
- A crowd held up for six seconds, in a queue or in a long trench, does the same to the mountain beside it, also to the
  boulders round the battlefield. When the gate itself is blocked, everybody near it loses patience much sooner. Three
  pits in a row are still a corridor.

**Weapons.** You start with a pistol, your teeth and three baubles, for the nights only. Everything else comes in presents. Weapons have
five tiers, from sensible to outrageous, and the presents get sillier as the nights go by:

| Tier | Gun | What it does |
|---|---|---|
| 1 | Pistol | Never runs out |
| 1 | Rifle | Goes through several monsters in a queue |
| 1 | Shotgun | Shoves them into pits |
| 2 | Nail gun | Pins monsters in a pit or a corridor. Mends palisades |
| 2 | Flamethrower | Goes with the leaf blower. Burns your walls too |
| 2 | Freezer | Stops the queue; the frozen take triple damage. Turns water to ice, puts out fires and fuses |
| 3 | Rockets | Anything, roughly in that direction |
| 3 | Spark lights | Jump from monster to monster, and to Santas too close. Strongest in water |
| 3 | Minigun | Pushes you backwards unless you kneel |
| 3 | Saw blades | Bounce on from monster to monster, never back at you, until they get stuck in a wall, a tree or a rock |
| 4 | Candy railgun | Charges up, then goes through everybody in line, friends and palisades included. Only rock stops it |
| 5 | Gingerbread oven | Bakes two angry gingerbread men at a time. They run round obstacles to the nearest monster and nibble at it until they crumble |
| 5 | Black hole globe | A snow globe that pulls everybody in for two and a half seconds, and then takes them along |
| 5 | B.F.G. | The Big Festive Gun: a whole box of New Year fireworks over the horde. Harmless to walls and the tree |

| Tier | Melee | What it does |
|---|---|---|
| 1 | Teeth | What you have without any of these |
| 1 | Sock full of coal | Hits up to three and sends them flying |
| 2 | Jackhammer | Opens pits at night too, right under their feet. Cracks ice |
| 2 | Leaf blower | Blows monsters onto spikes, sizzling lights back, and fire onwards |
| 3 | Chainsaw | For the mouth of the corridor; every kill refuels it. Fells trees and palisades, sets off lights |
| 4 | Candy sabre | Cuts everybody in front and beside you, and bats sizzling lights back |

The best tier a present can hold is 2 on the first day, 3 on the second, 4 on the third and 5 from the fourth on. The odds are
`tierOdds` in `sim/arsenal.go`. The name and the ring of a weapon have the colour of its tier: white, green, blue, purple, orange.

**The Santa mecha** comes down by parachute on the day before every fifth night. There is one for all: whoever stands next to it gets in with
△ / Y, and out again the same way.

| Button | In the mecha |
|---|---|
| Gun | Big minigun on the right arm |
| Melee | Chainsaw on the left arm |
| □ / X | Six seeking missiles that go off as fireworks, every three seconds or so |
| Dash | Down on its knees, then a leap that ends in a stomp |

It walks, step by step. One foot stays in the snow while the other swings past it, and the body surges over the one that stands. It takes two steps a
second, is a good deal slower than a Santa, finishes the step it has begun and then brings its feet together, in half a second or so. The legs turn
only while a foot is in the air, so turning right round takes it three steps on the spot. The torso turns on the legs like a turret, and the guns
fire where it points, not where the stick does. It walks backwards if it has to shoot the other way. Whoever it walks into or steps on gets hurt:
small ones die, bigger ones are thrown aside, and each costs it some speed. Spruces go down as well. Friends are only pushed aside. It starts up for a
moment when somebody gets in, and comes to a stop before it lets them out.

- **Fuel:** walking, shooting, sawing, missiles and leaps all use it, and it cannot be refuelled. When it runs out you climb out. Standing still costs nothing.
- **Damage:** it takes the hits instead of the Santa inside, and nothing mends it.
- **Empty, it is a decoy:** the horde goes for it as it does for the tree, whichever is closer.
- **When it breaks** it throws its Santa out, and a second later it blows up with everything around it.

The bars under it show what it can still take, and its fuel.

Baubles have a pocket of their own. Two more every morning.

**Night.** No digging without a jackhammer, but you can still carry and place.

- **Friendly fire is always on.** Explosions hurt everyone, the thrower included.
- **Bullets destroy** palisades, slowly (about 60 hits), and set off lit spruces. Four explosions break a
  palisade. Spikes lie below the line of fire: they wear out in use, and explosions wear them faster.
- **Suits get bloody** from wounds and close kills. Wading through an ice hole washes them.

**Things that go wrong**

| Hazard | What happens |
|---|---|
| Spikes | Santas fall on them too, and are stuck for a moment |
| Explosions, shotgun, boss | Throw everybody nearby, often into the pit you just dug |
| Lights | A hit or a fire lights the fuse, also when they are in your hands. Throw them |
| Fire | Burns down trees and chars palisades: a third of one goes each time. Burning monsters run faster and spread it. Water puts a Santa out |
| Ice | You slide. Digging or blowing it up opens a hole |
| Reindeer | From night 2 a wild herd comes over the mountains at the top, in a wide column down the field. The ground shakes for three seconds and red arrows show where. They run round walls, rocks and the tree at full speed, leap over pits and break nothing. Being run over costs up to 18 hp and throws you aside, but monsters suffer as well. Get out of the way, dash, or stand on a rock. They cannot be shot |
| Hell gates | The naughtiness radiating from them glows green and makes a Santa throw up and reel away, two and a half cells from the gate, day and night. Nothing can be dug or built in the glow, and what stands there when a new gate opens is gone |

**It gets worse.** Elves come from night 2, snowmen from night 3, trolls from night 4. From night 3 a dark sleigh
bombs you with sizzling lights; pick one up in time and throw it back. From night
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
dead return at dawn. The game ends when every Santa is dead at the same time, so a solo
player never gets to be a ghost.

**Mornings** heal everybody fully, also those who were dead. Nothing else does: the horde leaves no candy canes.

**How many monsters come** only depends on the night and the number of Santas, never on how well you are doing:

| Santas | First night | More each night | Night 5 | Night 10 |
|---|---|---|---|---|
| 1 | 4 | 4 | 20 | 40 |
| 2 | 15 | 20 | 95 | 195 |
| 3 | 26 | 33 | 158 | 323 |
| 4 | 36 | 48 | 228 | 468 |
| 5 | 45 | 57 | 273 | 558 |
| 6 | 53 | 66 | 317 | 647 |

The numbers are `Waves` in `sim/rules.go`, chosen so that bots last about equally long in teams of any size. Two Santas get more than twice
as many as one: somebody alone has nobody to watch their back.

## Build

Needs Go 1.27, Python 3 and, for Linux, a C compiler and headers
(`apt install gcc libgl1-mesa-dev xorg-dev libasound2-dev`).

```sh
./build.sh
```

| Path | Content |
|---|---|
| `sim/` | All game logic, no graphics or sound. Also the bots |
| `synth.go`, `choir.go` | Sound effects, the choir of the title screen, the mix |
| `music.go` | The band: synthesizer, drums, reverb, echo, and the conductor that follows the game |
| `score.go` | The tunes |
| `draw.go`, `gfx.go`, `assets/shaders/` | Deferred renderer, 1920×1080: lights, shadows, bloom, gore decals. On a 1920×1080 screen it draws straight to the screen |
| `view.go` | Turns the simulation's events into blood, sparks and sounds |
| `hud.go`, `hints.go`, `settings.go` | HUD, title, pause, advice, settings |
| `sim/gate.go` | What radiates from the gates, and the way over the mountains |
| `sim/herd.go` | The reindeer |
| `sim/arsenal.go`, `sim/toys.go`, `sim/mecha.go` | Weapons and their tiers, what flies about by itself, and the mecha |
| `tools/arsenal/` | What each weapon and the mecha are worth: `go run ./tools/arsenal` has bots play with it |
| `sim/day.go` | The sleigh and the stages of the day |
| `tools/render/` | Models all sprites as distance fields and ray-marches them into `assets/*.png`. Run `go run ./tools/render assets` after changing a model (half an hour on 4 cores). `go run ./tools/render assets sleigh,rail` renders only those anew and keeps the others. With an empty directory instead of `assets` one gets nothing else, for a look |
| `assets/fonts/` | Bebas Neue and Creepster, SIL Open Font License |
| `sim/rules.go` | The numbers of the core loop, before and after tuning |
| `tools/playtest/` | Compares the plans and where bots get stuck |
| `tools/quality/` | Plays, scores and tunes the game, and plots how it developed |
| `input.go`, `main.go` | Devices, title screen, game loop |
| `online.go` | Rooms: code entry, who sits where, what guests see |
| `session/` | One game on several couches: the host's input log, and the guests' guesses and corrections |
| `link/` | Connects couches by a room code: UDP hole punching, STUN, MQTT relay, encryption |

### Music

Everything is synthesized while playing, from old carols: Jingle Bells and Deck the Halls by day, Carol of the
Bells and God Rest Ye Merry, Gentlemen on alternate nights, Dies irae for the Grand Krampus, Joy to the World at dawn.
Each instrument has the levels at which it plays, and joins or leaves on a bar line:

| | Level is | From, to |
|---|---|---|
| Day | The stage | Double bass and brushes, up to horns and strings for the presents |
| Night | How many monsters are how close, and whether the tree is being hurt | A music box over a drone, up to everybody. It rises at once and calms down over a few bars |
| Grand Krampus | How badly he is hurt | |

`WAV=dir go test -run TestSongs .` writes every song at every level into `dir`.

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

**How it developed.** Ten early stages of the rules, 60 sessions each with the bots of that time. Data:
`tools/quality/history.json`, drawn by `tools/quality/plot.py`.

![Quality measures by stage](release/quality.png)

**The present rules** against the ones before them, with today's bots in the same worlds with 1–6 players (64 sessions each).
Teams play all five plans. Scores move by about 0.02 from one set of worlds to the next, so the gain in score is within the noise,
while the shift from building to shooting is not. Nights have become easier to predict, which is the price.

| | Before | Now |
|---|---|---|
| Score | 0.565 | 0.579 |
| Action: share of the night with monsters close | 0.54 | 0.67 |
| Uncertainty, higher is better | -0.17 | -0.23 |
| Night's share of the time | 36% | 38% |
| Night spent dead | 21% | 18% |
| Damage to Santas done by the horde, the rest being accidents | 25% | 42% |
| Minutes with 1 / 2 / 3 / 4 / 5 / 6 players | 8 / 7 / 8 / 8 / 11 / 9 | 13 / 13 / 15 / 13 / 14 / 13 |

Shorter building stages, larger waves from the start and stronger spikes did that, with milder accidents and a horde that bites harder.
Monsters behind rocks climb out, and two that meet head-on in a narrow passage change places: no night stalled in 135 games.

Rocks that cannot be broken but climbed, trampling, and teams that also play the long walls came after that table. In the same 64
worlds the score went from 0.579 to 0.571 (within the noise), action from 0.67 to 0.68, and games got shorter: 10 minutes on
average instead of 13, and 7 instead of 13 for one player.

**Plans**, nights that four players last, 24 other worlds per number, standard error 0.1–0.4 (`go run ./tools/playtest -brief`). These are with the short
days, walls before spikes and any number of weapons, but from before the waves of today ([PLAYTEST.md](PLAYTEST.md) has newer ones); the tables above are older:

| Bots | Castle | Hedgehog | Ambush | Rovers | Long walls | Guns only |
|---|---|---|---|---|---|---|
| Beginners | 2.2 | 1.9 | 2.0 | 2.2 | 2.3 | 2.5 |
| Average | 4.6 | 5.0 | 4.7 | 4.8 | 4.7 | 4.5 |
| Expert | 8.2 | 8.4 | 8.5 | 8.3 | 8.7 | 6.4 |

Preparation pays for those who know how. For beginners and average bots it makes no clear difference.
One wall per side beats one long ring with a single hole for everybody: 9.3 against 8.5 nights for experts, though that is
within two standard errors.

**A learned bot** was tried and dropped: a network with four neurons on top of the hand-written judgement of a step, trained with an
evolution strategy on 225 close nights. In 216 pairs of new sessions it made no difference (+0.4 ± 0.3 nights, then -0.2 ± 0.3).

**Limits**

- Bots are not people. They talk to nobody, finish the stages of a day faster, and fun is not measured.
- Uncertainty is still negative: many nights are decided before they end.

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

What players have said, and what came of it, is in [PLAYTEST.md](PLAYTEST.md). It has been played on Windows 11,
where it stutters for a reason not yet known. Not checked on hardware: pads on Linux, and real sound output.
