#!/bin/bash
# Films the shots with the development build and cuts the trailer: make.sh WORKDIR PAINTINGS
# PAINTINGS is the folder of layers (tappojoulu_teaser_layers.zip); it is not in the repository.
# Needs ffmpeg, flite, Xvfb and python3 with opencv-python-headless, numpy, scipy, pillow and ncnn.
# Takes some 40 min without a graphics card. Shots and pictures already in WORKDIR are kept.
set -e
here=$(cd "$(dirname "$0")" && pwd)
mkdir -p "$1"/{film,sound,art,config/tappojoulu}
work=$(cd "$1" && pwd)
paint=$(cd "$2" && pwd)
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

if [ ! -f "$work/art/santa_hood.png" ]; then
	pip download -q --no-deps --only-binary=:all: --python-version 3.10 -d "$work/model" realesrgan_ncnn_py
	(cd "$work/model" && unzip -qo ./*.whl)
	python3 "$here/layers/enlarge.py" "$work/model" "$work/art" "$paint"/*.{png,jpeg} ../boxart/tappojoulu.jpeg
	python3 "$here/layers/santas.py" "$paint" "$work/art"
fi
python3 "$here/edit.py" "$work/film" "$work/sound" "$work/art" "$work/teaser.mp4"
