#!/bin/bash
# Films the C64 game in VICE and cuts its trailer: make.sh WORKDIR ARTDIR
# ARTDIR has the enlarged paintings, see pc-tappojoulu/tools/trailer/make.sh (it leaves them in WORKDIR/art).
# Needs what the tests need (x64sc, its ROMs, cc65, Xvfb) and ffmpeg, opencv-python-headless, numpy, scipy, pillow.
# Takes some 20 min. The players' health is topped up while filming, and the night is chosen; the rest is real play.
set -e
here=$(cd "$(dirname "$0")" && pwd)
mkdir -p "$1/film64"
work=$(cd "$1" && pwd)
art=$(cd "$2" && pwd)
export FILM="$work/film64"
# The two generated clips of the opening, datacenter.mp4 and ram_yank.mp4, are not in the repository: put them in WORKDIR.
if [ ! -d "$FILM/video" ]; then
	mkdir -p "$FILM/video/server" "$FILM/video/ram"
	# five seconds make six: it creeps before the eyes open
	ffmpeg -v error -i "$work/datacenter.mp4" -vf "scale=1920:-2:flags=lanczos,setpts='(T+1.25*(1-exp(-T/0.5)))/TB',minterpolate=fps=50:mi_mode=mci:mc_mode=aobmc:vsbmc=1" -q:v 2 "$FILM/video/server/%04d.jpg"
	ffmpeg -v error -i "$work/ram_yank.mp4" -vf "scale=1920:-2:flags=lanczos" -q:v 2 "$FILM/video/ram/%04d.jpg"
fi
"$here/../build.sh"
[ -e /tmp/.X11-unix/X99 ] || { Xvfb :99 -screen 0 1280x1024x24 & trap 'kill $!' EXIT; sleep 2; }
cd "$here/film"
if [ ! -f "$FILM/song_night/log.json" ]; then
	# name port seed night gun1 gun2, then what the script says
	python3 play.py a2 6612 2 7 3 2 0 12
	python3 play.py a3 6613 3 5 1 2 0 14
	python3 wild.py w1 6650 3 7 3 2 6 1000 0
	python3 wild.py w2 6651 5 8 3 3 6 1100 14
	python3 wild.py w3 6652 8 9 1 3 5 1100 16
	python3 songs.py title 1850 6671
	python3 songs.py night 1500 6672
fi
python3 "$here/cut.py" "$FILM" "$art" "$work/teaser64.mp4"
