#!/bin/sh
set -e
cd "$(dirname "$0")"
python3 gfx.py gfx.s >/dev/null
python3 music.py musicdata.s 2>/dev/null
cl65 -t c64 -g -Oirs -o tk.prg -Ln tk.lbl -m tk.map -Wl -D,__HIMEM__=0xC000 main.c sys.s gfx.s music.s musicdata.s
cl65 -t c64 -g -Oirs -DBOT -o tkbot.prg -Ln tkbot.lbl -Wl -D,__HIMEM__=0xC000 main.c sys.s gfx.s music.s musicdata.s
cl65 -t c64 -g -Oirs -DPROF -DBOT -o tkprof.prg -Ln tkprof.lbl -Wl -D,__HIMEM__=0xC000 main.c sys.s gfx.s music.s musicdata.s
rm -f *.o
