# Tappojoulu (C64 Christmas edition)

A Christmas edition of [Tappokäytävä C64](../c64-tappokaytava/), played with **joysticks only**, by
one to four players. Santa flies in with his sleigh and brings the tools, up to four more Santas build and shoot,
and the Krampuses come at night in falling snow. The SID soundtrack is built on public-domain
Christmas melodies.

| | |
|---|---|
| ![Title screen with falling snow](screenshots/title.png) | ![Day: the sleigh has landed with wooden walls](screenshots/day.png) |
| Title screen | Day: the sleigh has landed with wooden walls |
| ![Night 4: the horde comes along the route to the fort](screenshots/night.png) | ![A present and the guns that come out of them](screenshots/present.png) |
| Night 4: the horde comes along the route to the fort | A yellow present, and guns lying in the snow (purple) |
| ![Red text JOULUDUO! over the field](screenshots/combo.png) | ![Title screen in rally English](screenshots/title-rally.png) |
| A combo by both players, in bullet time | The rally English version |

`release/aaninayte.mp3` is a 46-second recording of the music: title → day → night while shooting.

## Run

- **VICE:** open `tappojoulu-fi.d64` from the [releases page](https://github.com/yorak/killcorridor/releases) in `x64sc`. See [Linux setup](#linux-setup).
- **Rally English:** `tappojoulu-en.d64` is the same game with its instructions in *rallienglanti*, the
  English of Finnish rally and F1 drivers: Finnish sentences in English words, no articles ("now is night. krampus
  come!"). Gun names and combo shouts stay in Finnish. The commands below work with either disk.
- **Real C64:** `LOAD"*",8` then `RUN`. It has not been tested on real hardware.
- **Joysticks:** port 2 is the green Santa, port 1 the blue one. Fire starts the game. The others
  can join at any time by pressing fire. The game never reads the keyboard.
- **Players 3 and 4** (orange and purple) need a four-player adapter in the user port, the Protovision type
  (also known as CGA or Classical Games). There is nothing to switch on. It has been tested only in VICE. Unplug
  other user port devices: the game could take their signals for joysticks.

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
   x64sc -joydev2 4 -joydev1 5 tappojoulu-fi.d64
   ```

With four gamepads and the emulated adapter:

   ```sh
   x64sc -userportdevice 3 -joydev2 4 -joydev1 5 -joydev3 6 -joydev4 7 tappojoulu-fi.d64
   ```

**No gamepads?** Two can play on one keyboard. Save this as `~/.config/vice/vicerc` (it replaces any
VICE settings you already have there) and run `x64sc tappojoulu-fi.d64`:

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

| Santa | Move | Fire |
|---|---|---|
| Green (port 2) | W A S D | Space |
| Blue (port 1) | Arrow keys | Right Ctrl |

Set `ConfigVersion` to your VICE version if it differs. You can change the keys in VICE's joystick settings.

## Story

Same world as the [PC version](../pc-tappojoulu/): *"In a world of peace, one tree stands alone. But this year
everyone is on the naughty list. He made a list. He checked it twice. And then he reloaded."* By day Santa parks
his sleigh and hands out shovels, spikes, walls and explosive lights, and his presents hold the guns. By night
hell gates open and the Krampuses come. The C64 has no tree to defend, ghosts or dark sleigh.

## How to play

Survive as many nights as you can. Your score is your kill count.

| Input | Action |
|---|---|
| Stick | Move |
| Fire by day | Use the item you carry on the cell in front: green icon if it works there, red if not. Holding fire keeps your facing. Guns don't fire by day |
| Fire at night | Shoot. Holding fire keeps your facing, so you can back off while shooting |
| Walk over the sleigh bed | Pick up the item under you. It replaces a different one you were carrying |

The icon beside your health bar shows what fire does right now: shovel, spikes, wooden wall or lights
in yellow, or your gun. The gun is blue while holstered by day and white at night. When player 3 or 4 joins, the
status line switches to four columns, and the time and kill count move to the second line.

By day the sleigh flies in from the top four times, always in this order, and waits 5–18 seconds. It
carries two items at a time in its bed. Take one, place it and come back (you can't build where the bed stands):
a new one appears after a moment.

The more players, the shorter the day, but the longer the wait for the first sleigh, so that there is time to agree on a plan
while the route already shows:

| | 1 player | 2 | 3 | 4 |
|---|---|---|---|---|
| Day | 72 s | 65 s | 57 s | 50 s |
| First sleigh lands after | 4.8 s | 4.8 s | 5.4 s | 6 s |

The sleigh brings about 9–10 walls a day for the whole team: a section of wall beside a trap, not a whole fort at once. Players
who join before the first sleigh change the day to that of the bigger team. Later ones do so the next morning.

| Load | Use |
|---|---|
| Shovel (lapio) | Digs pits, which slow monsters down. Also removes rocks, walls and spikes. You keep it until the next sleigh lands |
| Spikes (piikit) | On snow or in a pit. One step kills a Krampus or an elf and hurts the rest. Three bodies fill the pit (it turns purple before the last one), and the rest walk over the heap. New spikes can go on top. A Grand Krampus tramples spikes flat |
| Wooden wall (puuseinä) | Blocks the way until monsters break it |
| Christmas lights (valot) | Only on a spruce. When a monster comes next to it, the fuse burns for about a second and the tree explodes. The tree is then spent |

- **Day:** at dawn, red dots show the route the monsters will take that night, from their caves to the
  middle of the field. A red X marks something they will break through. The route doesn't change while
  you build, so plan traps along it. Walls and traps left standing shape the next dawn's route.
  Then night falls, and anything still in your hands is lost.
- **Monsters** follow the route until they come within 6 cells of a player, are shot at (a near miss is
  enough) or reach the end. Then they hunt the nearest player. In a crowd some walk beside the route.
- **Night:** guns overheat, so fire in bursts. Shooting a tree with lights sets it off at once. The lights never hurt the players.
- **Enemies:**
  - **Krampus:** purple, horned, tongue out. The basic horde.
  - **Elf** (from night 2): small, green, red cap. Fast and weak.
  - **Snowman:** top hat, red eyes, dynamite belt. Explodes when killed, so kill it at range. The blast hurts
    you and breaks walls.
  - **Troll:** a lump of blue ice. Tough and breaks walls fast.
  - **Grand Krampus** (*Suurkrampus*, from night 5, or night 4 with two or more players): 2×2 cells, with long horns, a
    chain and a stolen Santa hat. It rips out walls, trees and boulders in its way and throws the walls at you.
    Ripping one out stuns it for a moment. Step aside when you see a wall coming; it stays standing where it
    lands. Every hit makes the Grand Krampus flinch, so concentrated fire brings it down early, and so does one
    spruce with lights. It turns yellow when half dead.
- **Dawn** gives +40 hp, grows three new spruces and brings a fallen player back with 50 hp. Nothing else heals.
- **Game over:** fire starts a new game with the same players. After 40 seconds the title returns.
- **Combos:** kills in quick succession form a chain. The 3rd, 5th, 8th and 12th kill of a chain start
  1.5 s of bullet time: monsters move at quarter speed, players at half speed, guns fire at full speed and
  the music slows down. A big red message pops up, such as MASSAMURHA! or JOULURAUHA RIKOTTU!. If two or more
  players scored in a short chain, it is JOULUDUO!. After bullet time there is a 5 s break before the next.
- **Difficulty:** each kind of monster is equally tough, fast and strong every night. Later nights bring more
  of them, faster, with more of the nasty kinds. Each number of players has its own numbers (`dif` in
  `main.c`). Night 1 has 17, 26, 34 and 40 monsters for one to four players, and each later night adds 7, 18, 24 or 28,
  up to 200. The kinds arrive one night at a time: only Krampuses on night 1, elves and snowmen on night 2, trolls on
  night 3 and the Grand Krampus on night 4 (5 alone).
- **Boxing monsters in doesn't work:** they chew through wooden walls, and boulders never seal a cave (the
  game checks each new field and draws another if they do).

### Presents and guns

Each player carries one gun. Once a day, just before Santa leaves for the last time (with the Christmas lights), he
throws a few presents into the snow: two, three with two or three players, or four with four, but never more than four
unopened ones on the field. Night falls about 10 seconds after he leaves, so open them right away. Walk on a present
to open it, and a gun drops next to it, off your path. Its name is shown. Walk on the gun to swap it for yours; your
old gun is gone. If you don't like it, just leave it there: guns still lying in the snow melt away
at nightfall, but unopened presents stay.

| Gun | Character |
|---|---|
| Pyssy | The starting gun. Long range, each bullet goes through 3 monsters |
| Haulikko (shotgun) | Three rays with double damage, but short range |
| Sarjatuli (machine gun) | Fires nearly twice as fast, each bullet goes through 2 |
| Singko (rocket launcher) | Explodes on impact and overheats on every shot. Breaks your own walls, but doesn't hurt players. Weak against trolls and snowmen |

A new game starts with the pyssy.

## What differs from the base game

- **Controls:** no keyboard, no build menu and no resource counters. Tools come from the sleigh one at a time.
  Grenades, rage, stone walls, gift bombs and pause are gone.
- **Players:** the `Player` struct `pl` in zero page is the player whose turn it is, and the array `pn` holds the others.
  All player code works on `pl`; `swap_pl` in `sys.s` swaps another player in for their turn. At night the path search
  starts from every player. With three or four, two take their turn in each frame, moving two frames' worth.
- **Speed:** drawing, bullet rays, movement and collisions are in `fast.s`. A ray also looks at the cells beside it,
  so a near miss alerts monsters without going through all of them.
- **Sprites:** all eight are in use with four players: the Santas take 0–3, gibs 4–6 and the explosion 7. By day the
  sleigh takes 4–7. The item in front of a player is a sprite only while sprites 2 and 3 are free; otherwise it is a
  blinking character.
- **Paths:** at dawn one search from the middle of the field gives the route, which is kept at `$C400`
  for the night. At night a second search tracks the players for the monsters that hunt. Monsters go
  through a wall only when walking around it costs more.
- **Input:** the CIA 1 ports are set to inputs and the KERNAL keyboard scan is off, so port 1 reads
  cleanly. The adapter is read from `$DD01`: PB7 selects joystick 3 or 4, PB0–3 are the directions, PB4 is the fire
  button of 3 and PB5 that of 4. Without an adapter the lines read as "not pressed".
- **Graphics:**
  - Santa sprites, the sleigh and reindeer, and five new enemy types. In flight the sleigh
    takes four sprites: two reindeer, front and bed. When it lands, the bed and its items turn into 3×3
    characters, using codes that only the night's combo text needs otherwise. That frees its sprite
    for the presents Santa throws.
  - Spruces with red baubles, snow-capped rocks and ice holes.
  - Grey snowfield by day, black snowy night.
  - Snowfall: the floor characters are rewritten every 2–4 frames (`snow_step` in `sys.s`).
    The gore and rubble characters get the same flakes, so they read as ground.
    It drifts gently by day and blows diagonally at night. It also snows on the title screen.
- **Gore:** wounded enemies leave blood trails in the snow, and big kills also splatter
  diagonally. A first hit leaves drops, a kill or more blood on the same spot makes a pool,
  three shapes of each. A pool that is hit again turns the whole tile red.
- **Music:** `music.s` is a small SID player called from the line-250 raster IRQ. `music.py`
  compiles the songs into `musicdata.s`. The player does a hard restart before notes (gate off and
  ADSR `$0F00` two frames ahead, then a test-bit frame), delayed vibrato, a pulse-width sweep
  between limits, a low-pass filter with an envelope on the bass voice, and a groove that alternates
  step lengths. Kick drums start inside bass notes, so they don't cost a voice.

  | Song | Content |
  |---|---|
  | Title | Jingle Bells in C minor, heavy drums and arpeggios |
  | Day 1 | Jingle Bells in C major: verse, chorus, and the chorus again two semitones up. Swung, with off-beat chords |
  | Day 2 | O Christmas Tree: a music box, then a village brass band. The spring runs down as the day ends, a bomb whistles, the tree blows up and somebody winds the box again |
  | Day 3 | Greensleeves in A minor: flute and harp over a drone. *Dies irae* tolls under the second verse, and a clock and a heartbeat bring in the night |
  | Night 1 | Carol of the Bells ostinato in G minor over a descending bass, with an original lead theme, a breakdown and a build-up |
  | Night 2 | God Rest Ye Merry, Gentlemen as surf punk in E minor. "Comfort and joy" is a polka |
  | Night 3 | In the Hall of the Mountain King: tiptoes in and speeds up bar by bar, reaching a stampede in half a minute, about as long as an early night lasts. A longer night loops only the stampede. Giggling goblins and a hard-sync siren |
  | Dawn | Fanfare, then the song of the coming day |
  | Death | Short dirge |

  Night songs loop until the last monster is dead. The dawn fanfare then starts on the next beat, in the night song's tempo. Days and nights each go round in threes. From night 4 the night songs play faster: Carol of the Bells by a third.
  Tempo is in sixteenths of a frame per step, so a song can speed up smoothly.

  The melodies are public domain: Jingle Bells (James Lord Pierpont, 1857), the Shchedryk
  ostinato (Mykola Leontovych, 1914), O Tannenbaum and Greensleeves (traditional), God Rest Ye Merry, Gentlemen
  (traditional) and In the Hall of the Mountain King (Edvard Grieg, 1875). The arrangements and the night's lead theme are original.
- **Sound effects** share SID voice 0 with the music. While an effect plays, the music's voice 0
  (mostly drums) drops out; melody and bass keep playing.

## Build

Requires cc65 (tested with 2.19) and Python 3.

```sh
./build.sh
mkdir -p release; c1541 -format "tappojoulu,tj" d64 release/tappojoulu-fi.d64 -write tk.prg "tappojoulu"
mkdir -p release; c1541 -format "tappojoulu,tj" d64 release/tappojoulu-en.d64 -write tkrally.prg "tappojoulu"
```

`build.sh` generates `gfx.s` and `musicdata.s`, then builds `tk.prg` (release), `tkrally.prg`
(rally English: `-DRALLY` picks the second text of every `TR(fi, en)` in `main.c`) and `tkbot.prg` (play-test bot). It fails if the program grows past `$9800`,
and prints the free space by area. The variables are at `$0400`, and the KERNAL ROM is switched out for the whole game: the `HI`
segment (music player and data, world generation and title; in the bot build, the bot) runs from the RAM under it.
The C stack grows down from `$C000`. The graphics load at `$9800` (`c64.cfg`)
and are copied to video memory at startup, before the work tables take over that space.

## Tests

VICE requirements are the same as in the [base game](../c64-tappokaytava/README.md#tests): `x64sc`,
`Xvfb :99` and the C64 ROMs. Run the commands from this folder.

| Command | What it checks |
|---|---|
| `python3 test/functest.py` | Real joystick ports and the four-player adapter (needs `xdotool`), joining, no shooting by day, sleigh stock, every tool, spikes filling up, the Grand Krampus, the route and when monsters leave it, boxed-in caves, reviving, restart, presents, guns, combos and bullet time, and that four players move and fire exactly like one |
| `python3 test/songs.py` | Song switching and tempo through seven nights |
| `python3 test/music.py <song> [length in 0.25 s]` | SID register dump: notes, hard restarts, player CPU time |
| `python3 test/tune.py <song> <seconds> song.dump dump`, then `python3 test/render.py song.dump song.wav [6581\|8580]` | Plays one song (names in `SONGS` in `music.py`) with the real player but without the game, and renders it with reSIDfp in seconds (needs `pip install pyresidfp numpy`) |
| `python3 test/stress.py <1–4> [gun 0–3] [seed] [monster cap]` | Night 8 with a full field, everyone moving and firing: fps, monster count, path delay |
| `python3 test/profile.py <1–4>` | Cycles per frame by function under the same load, from VICE's instruction history |
| `python3 test/screenshots.py` | Title, sleigh, day, lights, night and present screenshots. `rally`: the rally English title |
| `python3 test/sound.py night 3 12` then `python3 test/pitch.py snd_night.wav 3.4 12 0.16 300 1000` | Records a WAV in real time and prints the dominant pitches (needs numpy) |
| `python3 test/demo.py` | Records the demo to `demo.wav`. Convert it with `ffmpeg -ss 2.3 -i demo.wav -af loudnorm -ac 1 -b:a 128k demo.mp3` |
| `python3 test/bal.py <1p–4p> <build\|novice\|shoot\|nshoot\|idle\|greedy\|drunk\|pacifist\|human> <seeds> <port> [last night] [first night] [gun 0–3]` | Bot plays until it dies. With a gun number it keeps that gun and ignores presents |
| `python3 test/human.py <1–4> <games> [mix\|sharp\|casual\|slow] [at a time]` | Groups of human-like bots: game length, close calls, nights won after somebody fell, waiting while dead, combos, how each night hurts |

The bot (`bot.h`, only in `tkbot.prg`) plays through the joystick bits alone. By day it fetches
items one by one and builds a ring of wooden walls with one opening to the east, puts pits and
spikes on the dawn route, and lights in spruces, preferably beside the route. It opens presents and
swaps the pyssy for the first gun it finds. At night it lines up shots, backs off while firing, and
flees when the gun is hot. `shoot` skips the building, `idle` does
nothing, and `novice` and `nshoot` stand still half the time. `greedy` builds too, but opens every present first and
always swaps its gun. `drunk` staggers about and fires at random. `pacifist` builds by day and only runs away at night.
`human` builds and shoots like a person: it reacts 0.2–0.56 s late, drifts off now and then, aims or builds in the wrong
place, side-steps into line with a monster and runs when it is badly hurt. `human.py` draws a personality for each player. The `DIF` environment variable tries out
other difficulty numbers for that number of players. The bot build has no sound.

Groups of human-like bots with mixed personalities, 8 games each (`human.py`):

| | 1 player | 2 | 3 | 4 |
|---|---|---|---|---|
| The last one falls on night | 3–5 | 4–5 | 4–5 | 4–5 |
| Game length, minutes | 5–9 | 6–8 | 6–9 | 6–8 |
| Times a player gets to 30 hp or less and still sees the dawn, per game | 0.5 | 1.2 | 1.4 | 1.1 |
| Nights won after somebody fell, per game | – | 0.5 | 0.5 | 0.8 |
| Share of the game spent fallen | 1% | 2% | 4% | 6% |
| Health lost per player on nights 1, 2, 3, 4 | 2, 27, 41, 76 | 5, 67, 93, 109 | 12, 36, 86, 150 | 10, 39, 81, 146 |

Bots that never make mistakes last longer, 1–2 games each: the good builder until night 7 alone and with two players, 5 with three
and 7 with four. Three that only shoot fell on night 6, four on nights 6 and 8.

Presents used to come from every sleigh, with a day 4 seconds shorter. The bots on that rule (48 pairs of games with
one and two players) lasted on average 0.4 nights less, so presents once a day do not make the game harder for them.

Under the heaviest load (`stress.py`: night 8, full field, everyone moving and firing) one player gets about 49 fps with
36 monsters, two about 48 with 28, three about 44 with 32 and four about 38 with 36, the caps for each number of players.
By day four players get nearly the full 50.
Path updates take about 2 s, 3 s with four players.
