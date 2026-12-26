# Tappokäytävä (web)

The original version: a single HTML file with no dependencies. Canvas 2D graphics with lighting,
a flashlight cone, blood, gibs and screen shake. Sounds are synthesized in the browser with
Web Audio. Works on phones (twin virtual sticks) and on desktop.

Published as a Claude artifact: https://claude.ai/artifact/UHUGbRNFgMisdXFvKjH4Jc

| | |
|---|---|
| ![Title screen](screenshots/menu.jpg) | ![Night: firing down a walled corridor](screenshots/night-corridor.jpg) |
| Title screen | Night 1: firing down a walled corridor by flashlight |
| ![Spiked corridor on a phone](screenshots/spike-corridor-mobile.jpg) | ![Grenade blast and gore](screenshots/gore.jpg) |
| A spiked corridor, phone layout with the virtual stick | A grenade into the crowd |

## Play

Open `index.html` in a browser, or serve this folder as static files. Landscape works best on
phones. Sound starts on the first tap.

**Phone:** the left stick moves; the right stick aims and acts, with aim assist. The buttons at the
right edge switch mode: ASE (gun), KAIVA (dig) or RAKENNA (build).

**Desktop:**

| Input | Action |
|---|---|
| WASD or arrow keys | Move |
| Mouse | Aim |
| Left button | Act in the current mode |
| Right button | Dig |
| 1–3 | Mode: gun, dig, build |
| Q / E or mouse wheel | Switch weapon |
| F | Rage |
| N | Start the night now |
| P or Esc | Pause |

**Day:** dig and build walls, pits and spikes. **Night:** zombies (walker, runner, brute,
bloater) take the cheapest route to you. Leave one opening and turn it into a corridor. Bullets
pierce zombies in a line. Weapons: an overheating rifle, a shotgun, grenades and a flamethrower.

A short corridor in open ground does not steer the horde: zombies simply walk around it. Close
off the surroundings with walls, rock or water so that only one way in remains.

## Fullscreen and home screen

- **Android:** START switches to fullscreen landscape. The button in the top-right corner toggles
  fullscreen, and a tap restores it after leaving the app. The game pauses automatically when
  you leave.
- **iPhone:** Safari has no fullscreen API. Host the folder on your own address (for example
  GitHub Pages) and add it to the home screen. `manifest.json` and the icons make it start
  without browser bars.

## Files

| File | Purpose |
|---|---|
| `index.html` | The whole game |
| `manifest.json`, `icon-*.png`, `apple-touch-icon.png` | Home-screen app metadata and icons |
| `tools/icon.js` | Regenerates the icons: `node tools/icon.js` |
| `tools/smoke.js` | Smoke test: opens the game at phone size, starts it, skips to night and fails on console errors. Screenshots go to `tools/out/`. Run `node tools/smoke.js` |

Both tools need Node.js with Playwright and Chromium.
