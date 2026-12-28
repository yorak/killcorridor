#!/bin/sh
set -e
cd "$(dirname "$0")"
python3 gfx.py gfx.s >/dev/null
python3 music.py musicdata.s 2>/dev/null
cl65 -t c64 -C c64.cfg -g -Oirs -o tk.prg -Ln tk.lbl -m tk.map -Wl -D,__HIMEM__=0xC000 main.c sys.s gfx.s music.s musicdata.s
# sama peli, ohjeet rallienglanniksi
cl65 -t c64 -C c64.cfg -g -Oirs -DRALLY -o tkrally.prg -Ln tkrally.lbl -Wl -D,__HIMEM__=0xC000 main.c sys.s gfx.s music.s musicdata.s
cl65 -t c64 -C c64.cfg -g -Oirs -DBOT --asm-define BOT -o tkbot.prg -Ln tkbot.lbl -Wl -D,__HIMEM__=0xC000 main.c sys.s gfx.s
rm -f *.o
# ohjelma ei saa yltää taulukoihin osoitteessa $9800 (sinne latautuu grafiikka)
for f in tk tkrally tkbot; do
  python3 - $f.lbl <<'PY'
import sys
d = {l.split()[2]: int(l.split()[1], 16) for l in open(sys.argv[1])}
end = d['.__BSS_RUN__'] + d['.__BSS_SIZE__']
print('%s: ohjelma loppuu $%04X, vapaata %d tavua' % (sys.argv[1], end, 0x9800 - end))
sys.exit(end > 0x9800)
PY
done
