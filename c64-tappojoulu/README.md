# Tappojoulu (C64 Christmas edition)

A Christmas edition of [Tappokäytävä C64](../c64-tappokaytava/), played with **joysticks only**, by
one or two players. Santa flies in with his sleigh and brings the tools, the elves build and shoot,
and the Krampuses come at night in falling snow. The SID soundtrack is built on public-domain
Christmas melodies.

| | |
|---|---|
| ![Title screen with falling snow](screenshots/title.png) | ![Day: the sleigh has landed with wooden walls](screenshots/day.png) |
| Title screen | Day: the sleigh has landed with wooden walls |
| ![Night: Christmas lights blow up a spruce](screenshots/night.png) | ![A present and the guns that come out of them](screenshots/present.png) |
| Night: Christmas lights blow up a spruce | A yellow present, and guns lying in the snow (purple) |
| ![Red text JOULUDUO! over the field](screenshots/combo.png) | |
| A combo by both players, in bullet time | |

`release/aaninayte.mp3` is a 46-second recording of the music: title → day → night while shooting.

## Run

- **VICE:** open `release/tappojoulu.d64` in `x64sc`. See [Linux setup](#linux-setup).
- **Real C64:** `LOAD"*",8` then `RUN`. It has not been tested on real hardware.
- **Joysticks:** port 2 is the green elf, port 1 the blue one. Fire starts the game. The other
  player can join at any time by pressing fire. The game never reads the keyboard.

### Linux setup

Tested on Ubuntu 24.04 with VICE 3.7.1.

1. Install VICE. It is in `multiverse` on Ubuntu and `contrib` on Debian.

   ```sh
   sudo apt install vice
   ```

2. The package has no C64 ROMs. Copy them from VICE's own source archive:

   ```sh
   wget https://downloads.sourceforge.net/project/vice-emu/releases/vice-3.7.1.tar.gz
   sudo tar xzf vice-3.7.1.tar.gz -C /usr/share/vice --strip-components=2 --no-same-owner \
     --wildcards 'vice-3.7.1/data/C64/*.bin' 'vice-3.7.1/data/DRIVES/*.bin'
   ```

3. Start the game from this folder. With two gamepads:

   ```sh
   x64sc -joydev2 4 -joydev1 5 release/tappojoulu.d64
   ```

**No gamepads?** Two can play on one keyboard. Save this as `~/.config/vice/vicerc` (it replaces any
VICE settings you already have there) and run `x64sc release/tappojoulu.d64`:

```ini
[Version]
ConfigVersion=3.7.1

[C64SC]
KeySetEnable=1
KeySet1North=119
KeySet1South=115
KeySet1West=97
KeySet1East=100
KeySet1Fire=32
KeySet2North=65362
KeySet2South=65364
KeySet2West=65361
KeySet2East=65363
KeySet2Fire=65508
JoyDevice1=3
JoyDevice2=2
```

| Elf | Move | Fire |
|---|---|---|
| Green (port 2) | W A S D | Space |
| Blue (port 1) | Arrow keys | Right Ctrl |

Set `ConfigVersion` to your VICE version if it differs. You can change the keys in VICE's joystick settings.

## How to play

Survive as many nights as you can. Your score is your kill count.

| Input | Action |
|---|---|
| Stick | Move |
| Fire by day | Use the item you carry on the cell in front: green icon if it works there, red if not. Holding fire keeps your facing. Guns don't fire by day |
| Fire at night | Shoot. Holding fire keeps your facing, so you can back off while shooting |
| Walk over the sleigh bed | Pick up the item under you. It replaces a different one you were carrying |

The icon beside your health bar shows what fire does right now: shovel, spikes, wooden wall or lights
in yellow, or your gun. The gun is blue while holstered by day and white at night.

By day the sleigh flies in from the top four times, always in this order, and waits 8–18 seconds. It
carries two items at a time in its bed. Take one, place it and come back (you can't build where the bed stands): a new one appears about a second later,
or twice as fast with two players.

| Load | Use |
|---|---|
| Shovel (lapio) | Digs pits, which slow monsters down. Also removes rocks, walls and spikes. You keep it until the next sleigh lands |
| Spikes (piikit) | On snow or in a pit. Hurts everything that steps on them, 16 times |
| Wooden wall (puuseinä) | Blocks the way until monsters break it |
| Christmas lights (valot) | Only on a spruce. When a monster comes next to it, the fuse burns for about a second and the tree explodes. The tree is then spent |

- **Day:** at dawn, red dots show the route the monsters will take that night, from their caves to the
  middle of the field. A red X marks something they will break through. The route doesn't change while
  you build, so plan traps along it. Walls and traps left standing shape the next dawn's route.
  Night falls after 68 seconds, and anything still in your hands is lost.
- **Monsters** follow the route until they come within 6 cells of an elf, are shot at (a near miss is
  enough) or reach the end. Then they hunt the nearest elf. In a crowd some walk beside the route.
- **Night:** guns overheat, so fire in bursts. Shooting a tree with lights sets it off at once. The lights never hurt the elves.
- **Enemies:**
  - Krampus: purple, horned.
  - Evil elf: yellow, fast.
  - Ice troll: tough, breaks walls fast.
  - Evil snowman: explodes when killed, so kill it at range. The blast hurts you and breaks walls.
- **Dawn** gives +40 hp, grows three new spruces and brings a fallen elf back with 50 hp. Monsters
  sometimes drop a candy cane (+30 hp).
- **Game over:** fire starts a new game with the same players. After 40 seconds the title returns.
- **Combos:** kills in quick succession form a chain. The 3rd, 5th, 8th and 12th kill of a chain start
  1.5 s of bullet time: monsters move at quarter speed, elves at half speed, guns fire at full speed and
  the music slows down. A big red message pops up, such as MASSAMURHA! or JOULURAUHA RIKOTTU!. If both
  players scored in a short chain, it is JOULUDUO!. After bullet time there is a 5 s break before the next.
- **Two players:** twice as many monsters per night, arriving more than twice as fast. They are a third
  faster, hit 1.5 times as hard, get tougher every other night, and the nasty types come two nights earlier.

### Presents and guns

Each elf carries one gun. Every time Santa leaves, he throws a few presents into the snow: two, or
three with two players, but never more than four unopened ones on the field. Walk on a present to open
it, and a gun drops next to it, off your path. Its name is shown. Walk on the gun to swap it for yours;
your old gun is gone. If you don't like it, just leave it there: guns still lying in the snow melt away
at nightfall, but unopened presents stay.

| Gun | Character |
|---|---|
| Pyssy | The starting gun. Long range, each bullet goes through 3 monsters |
| Haulikko (shotgun) | Three rays with double damage, but short range |
| Sarjatuli (machine gun) | Fires nearly twice as fast, each bullet goes through 2 |
| Singko (rocket launcher) | Explodes on impact and overheats on every shot. Breaks your own walls, but doesn't hurt elves. Weak against trolls and snowmen |

A new game starts with the pyssy.

## What differs from the base game

- **Controls:** no keyboard, no build menu and no resource counters. Tools come from the sleigh one at a time.
  Grenades, rage, stone walls, gift bombs and pause are gone.
- **Two players:** `Player` structs `pl` and `p2` in `main.c`. All player code works on `pl`, and
  `swap_pl` in `sys.s` swaps the two for player 2's turn. At night the path search starts from both elves.
- **Paths:** at dawn one search from the middle of the field gives the route, which is kept at `$C400`
  for the night. At night a second search tracks the elves for the monsters that hunt. Monsters go
  through a wall only when walking around it costs more.
- **Input:** the CIA 1 ports are set to inputs and the KERNAL keyboard scan is off, so port 1 reads
  cleanly.
- **Graphics:**
  - Elf sprites, Santa's sleigh and reindeer, and four new enemy types. In flight the sleigh
    takes four sprites: two reindeer, front and bed. When it lands, the bed and its items turn into 3×3
    characters, using codes that only the night's combo text needs otherwise. Flying presents borrow
    an elf's target-cell sprite.
  - Spruces with red baubles, snow-capped rocks and ice holes.
  - Grey snowfield by day, black snowy night.
  - Snowfall: the three floor characters are rewritten every 2–4 frames (`snow_step` in `sys.s`).
    It drifts gently by day and blows diagonally at night. It also snows on the title screen.
- **Gore:** wounded enemies leave blood trails in the snow, and big kills also splatter
  diagonally.
- **Music:** `music.s` is a small SID player called from the line-250 raster IRQ. `music.py`
  compiles the songs into `musicdata.s`. The player does a hard restart before notes (gate off and
  ADSR `$0F00` two frames ahead, then a test-bit frame), delayed vibrato, a pulse-width sweep
  between limits, a low-pass filter with an envelope on the bass voice, and a groove that alternates
  step lengths. Kick drums start inside bass notes, so they don't cost a voice.

  | Song | Content |
  |---|---|
  | Title | Jingle Bells in C minor, heavy drums and arpeggios |
  | Day | Jingle Bells in C major: verse, chorus, and the chorus again two semitones up. Swung, with off-beat chords |
  | Night | Carol of the Bells ostinato in G minor over a descending bass, with an original lead theme, a breakdown and a build-up. Faster from night 5 |
  | Dawn | Fanfare, then the day song |
  | Death | Short dirge |

  The melodies are public domain: Jingle Bells (James Lord Pierpont, 1857) and the Shchedryk
  ostinato (Mykola Leontovych, 1914). The arrangements and the night's lead theme are original.
- **Sound effects** share SID voice 0 with the music. While an effect plays, the music's voice 0
  (mostly drums) drops out; melody and bass keep playing.

## Build

Requires cc65 (tested with 2.19) and Python 3.

```sh
./build.sh
c1541 -format "tappojoulu,tj" d64 release/tappojoulu.d64 -write tk.prg "tappojoulu"
```

`build.sh` generates `gfx.s` and `musicdata.s`, then builds `tk.prg` (release) and `tkbot.prg`
(play-test bot). It fails if the program grows past `$9800`. The graphics load at `$9800` (`c64.cfg`)
and are copied to video memory at startup, before the work tables take over that space.

## Tests

VICE requirements are the same as in the [base game](../c64-tappokaytava/README.md#tests): `x64sc`,
`Xvfb :99` and the C64 ROMs. Run the commands from this folder.

| Command | What it checks |
|---|---|
| `python3 test/functest.py` | Real joystick ports, joining, no shooting by day, sleigh stock, every tool, the route and when monsters leave it, reviving, restart, presents, guns, combos and bullet time |
| `python3 test/songs.py` | Song switching: title → day → night (speed by night) → dawn → day → death |
| `python3 test/music.py <title\|day\|night> [length in 0.25 s]` | SID register dump: notes, hard restarts, player CPU time |
| `python3 test/stress.py <1\|2> [gun 0–3]` | Night 8 with fast spawning, one or two players: monster count, path delay, fps |
| `python3 test/profile.py <1\|2>` | Sampling profiler under the same load |
| `python3 test/screenshots.py` | Title, sleigh, day, lights, night and present screenshots |
| `python3 test/sound.py night 3 12` then `python3 test/pitch.py snd_night.wav 3.4 12 0.16 300 1000` | Records a WAV in real time and prints the dominant pitches (needs numpy) |
| `python3 test/demo.py` | Records the demo to `demo.wav`. Convert it with `ffmpeg -ss 2.3 -i demo.wav -af loudnorm -ac 1 -b:a 128k demo.mp3` |
| `python3 test/bal.py <1p\|2p> <build\|shoot\|idle> <seeds> <port> [last night] [first night] [gun 0–3]` | Bot plays until it dies. With a gun number it keeps that gun and ignores presents |

The bot (`bot.h`, only in `tkbot.prg`) plays through the joystick bits alone. By day it fetches
items one by one and builds a ring of wooden walls with one opening to the east, puts pits and
spikes on the dawn route, and lights in spruces, preferably beside the route. It opens presents and
swaps the pyssy for the first gun it finds. At night it lines up shots, backs off while firing, and
flees when the gun is hot. `shoot` skips the building and `idle` does nothing.

Results at release, as the night the last elf fell. In normal games the bot opens presents. They
started from night 3 and were stopped after night 12:

| Bot | Seeds 1, 2, 3 |
|---|---|
| 1 player, builds | 12+, 7+ (out of time), 11 |
| 1 player, only shoots | 7 (seed 1) |
| 2 players, build | 8, 8, 8 |
| 2 players, only shoot | 6 (seed 1) |

One player who only shoots, with the gun fixed, from night 4 (measured before bullet time and
the fixed route were added):

| Gun | Seeds 1, 2, 3 |
|---|---|
| Pyssy | 7, 7 (seeds 1 and 2) |
| Haulikko | 10, 10, 7 |
| Sarjatuli | 7, 9, 9 |
| Singko | 11, 12+, 6 |

Under the heaviest load (night 8, fast spawning) one player gets about 49 fps with 36 monsters. Two
players get about 42 fps with 28, which is the cap in two-player games. Path updates lag up to about 2.4 s.
