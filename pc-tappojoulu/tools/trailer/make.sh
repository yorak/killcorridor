#!/bin/bash
# Films the shots with the development build and cuts the trailer: make.sh WORKDIR
# Needs ffmpeg, Xvfb and python3 with opencv-python-headless, numpy and pillow. Takes some 10 min
# without a graphics card. Shots already in WORKDIR/film are kept.
# Optional 16:9 pictures WORKDIR/stills/{peace,eyes,face,last}.png replace the box art close-ups.
set -e
here=$(cd "$(dirname "$0")" && pwd)
mkdir -p "$1"/{film,sound,stills,config/tappojoulu}
work=$(cd "$1" && pwd)
cd "$here/../.."
go build -tags demo -o "$work/game" .
WAV="$work/sound" go test -count=1 -tags demo -run TestTrailerSound .
echo '{"Hints":false,"Music":7,"Effect":8}' > "$work/config/tappojoulu/settings.json"
export XDG_CONFIG_HOME="$work/config"

# name bots seed skip length camera [flags]
while read -r name bots seed skip len cam flags; do
	[ -f "$work/film/$name.done" ] && continue
	echo "filming $name"
	xvfb-run -a "$work/game" -window -mute -quality 4 -demo "$bots" -seed "$seed" -skip "$skip" \
		-rec "$work/film/$name" -len "$len" -cam "$cam" $flags </dev/null 2>"$work/film/$name.log"
	touch "$work/film/$name.done"
done < "$here/shots.txt"

python3 "$here/edit.py" "$work/film" "$work/sound" "$work/teaser.mp4"
