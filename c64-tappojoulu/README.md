# Tappojoulu (C64 Christmas edition)

A Christmas edition of [Tappokäytävä C64](../c64-tappokaytava/). Santa fights Krampuses and other
monsters in falling snow, with an original SID soundtrack built on public-domain Christmas
melodies. Gameplay and balance are identical to the base game.

| | |
|---|---|
| ![Title screen with falling snow](screenshots/title.png) | ![Day: snowfield, spruces and the monsters' route](screenshots/day.png) |
| Title screen, with snow falling | Day: the red dots preview the monsters' route |
| ![Night: Krampuses in the corridor, blood in the snow](screenshots/night.png) | ![Death screen](screenshots/death.png) |
| Night 4: bullets through a line of Krampuses, blood trails in the snow | Santa has fallen |

`release/aaninayte.mp3` is a 44-second recording of the music: title → day → night while shooting.

## Run

- **VICE:** open `release/tappojoulu.d64` in `x64sc`. Joystick in **port 2**.
- **Real C64:** `LOAD"*",8` then `RUN`. It has not been tested on real hardware.

## How to play

Survive as many nights as you can. Your score is your kill count.

| Input | Action |
|---|---|
| Stick | Move Santa |
| Fire | Act in the current mode. Holding fire keeps your facing, so you can back off while shooting |
| SPACE | Mode: ASE (gun), KAIVA (dig), RAKENNA (build) |
| 1–4 | What to build (table below) |
| G | Bauble grenade |
| R | Rage when the bar is full: faster fire, no overheating, half melee damage, slower enemies |
| N | Start the night now |
| P | Pause |

| Key | Build | Cost |
|---|---|---|
| 1 | Snow wall (valli) | 1 snow (L) |
| 2 | Stone wall (muuri) | 2 stone (K) |
| 3 | Spikes (piikit), only in a pit | 1 stone |
| 4 | Gift bomb (lahja), explodes when shot | 2 stone + 1 snow |

- **Day:** dig snow (it leaves a pit and gives snow). Rocks and stone give stone, and trees give
  snow. Red dots show the monsters' route. A red X marks a wall they would rather break than
  walk around. Wall off the other sides and leave one long straight opening.
- **Night:** bullets pierce up to 3 monsters in a line. The gun overheats (LÄMPÖ), so fire in
  bursts. Pits and water slow monsters down, and spikes hurt them.
- **Enemies:**
  - Krampus: purple, horned.
  - Evil elf: green, fast.
  - Ice troll: tough, breaks walls fast.
  - Evil snowman: explodes when killed, so kill it at range. The blast hurts you and breaks walls.
- **Pickups:** a bauble gives +2 grenades and a candy cane +30 hp. **Dawn** gives +40 hp, +2
  grenades, +5 snow and +3 stone.

## What differs from the base game

- **Graphics:**
  - Santa sprite and four new enemy types.
  - Spruces with red baubles, snow-capped rocks, ice holes, gift bombs.
  - Grey snowfield by day, black snowy night.
  - Snowfall: the three floor characters are rewritten every 2–4 frames (`snow_step` in `sys.s`).
    It drifts gently by day and blows diagonally at night. It also snows on the title screen.
- **Gore:** wounded enemies leave blood trails in the snow, and big kills also splatter
  diagonally.
- **Music:** `music.s` is a small SID player called from the line-250 raster IRQ. `music.py`
  compiles the songs into `musicdata.s`. The format has instruments with per-frame wavetables
  (drums, arpeggios, octave "power" lead), pulse-width modulation, patterns with transposition,
  and song chaining.

  | Song | Content |
  |---|---|
  | Title | Jingle Bells in C minor, heavy drums |
  | Day | Jingle Bells in C major with sleigh bells, a power-lead chorus and an arpeggio bridge |
  | Night | Carol of the Bells ostinato in G minor with a descending bass, kick on every beat and bell harmonies. Faster from night 5 |
  | Dawn | Fanfare, then the day song |
  | Death | Short dirge |

  The melodies are public domain: Jingle Bells (James Lord Pierpont, 1857) and the Shchedryk
  ostinato (Mykola Leontovych, 1914). The arrangements are original.
- **Sound effects** share SID voice 0 with the music. While an effect plays, the music's voice 0
  (mostly drums) drops out; melody and bass keep playing.

## Build

Requires cc65 (tested with 2.19) and Python 3.

```sh
./build.sh
c1541 -format "tappojoulu,tj" d64 release/tappojoulu.d64 -write tk.prg "tappojoulu"
```

`build.sh` generates `gfx.s` and `musicdata.s`, then builds `tk.prg` (release), `tkbot.prg` (bot)
and `tkprof.prg` (profiler).

## Tests

VICE requirements are the same as in the [base game](../c64-tappokaytava/README.md#tests): `x64sc`,
`Xvfb :99` and the C64 ROMs. Run the commands from this folder.

| Command | What it checks |
|---|---|
| `python3 test/functest.py` | Pause, pickups, grenade, rage, death → high score → new game |
| `python3 test/songs.py` | Song switching: title → day → night (speed by night) → dawn → day → death |
| `python3 test/stress.py` | Night 8 with fast spawning: zombie count, fps, frame overruns |
| `python3 test/screenshots.py` | Title, day, night and death screenshots |
| `python3 test/sound.py night 3 12` then `python3 test/pitch.py snd_night.wav 3.4 12 0.16 300 1000` | Records a WAV in real time and prints the dominant pitches (needs numpy) |
| `python3 test/demo.py` | Records the 44-second demo to `demo.wav`. Convert it with `ffmpeg -ss 2.3 -i demo.wav -af loudnorm -ac 1 -b:a 128k demo.mp3` |
| `python3 test/bal.py <scenario> <seeds> <port>` | Bot balance runs, as in the base game |

Results at release: 48–50 fps with 36–40 enemies on screen. Under the heaviest load, path
updates lag up to about 2.8 s (base game: about 1.9 s).
