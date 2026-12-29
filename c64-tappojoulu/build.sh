#!/bin/sh
set -e
cd "$(dirname "$0")"
python3 gfx.py gfx.s >/dev/null
python3 music.py musicdata.s 2>/dev/null
cl65 -t c64 -C c64.cfg -g -Oirs -o tk.prg -Ln tk.lbl -m tk.map -Wl -D,__HIMEM__=0xC000 main.c sys.s fast.s gfx.s music.s musicdata.s
# sama peli, ohjeet rallienglanniksi
cl65 -t c64 -C c64.cfg -g -Oirs -DRALLY -o tkrally.prg -Ln tkrally.lbl -Wl -D,__HIMEM__=0xC000 main.c sys.s fast.s gfx.s music.s musicdata.s
cl65 -t c64 -C c64.cfg -g -Oirs -DBOT --asm-define BOT -o tkbot.prg -Ln tkbot.lbl -Wl -D,__HIMEM__=0xC000 main.c sys.s fast.s gfx.s
rm -f *.o
# ld65 pysähtyy, jos jokin alue vuotaa yli (c64.cfg). Tässä vain vapaa tila alueittain:
# ohjelma < $9800 (sinne latautuu grafiikka), muuttujat $0400-$07FF, HI KERNALin alla < $FFFA,
# lataus = grafiikka + HI:n kopio $9800-$BDFF
for f in tk tkrally tkbot; do
  python3 - $f.lbl <<'PY'
import sys
d = {l.split()[2]: int(l.split()[1], 16) for l in open(sys.argv[1])}
end = lambda s: d.get('.__%s_RUN__' % s, 0) + d.get('.__%s_SIZE__' % s, 0)
free = [('ohjelma', 0x9800 - max(end('ONCE'), end('BIGBSS'))), ('muuttujat', 0x0800 - end('BSS')),
        ('HI', 0xFFFA - end('HI')), ('lataus', 0xBE00 - d['.__HI_LOAD__'] - d['.__HI_SIZE__'])]
print('%s: vapaata' % sys.argv[1], ', '.join('%s %d' % x for x in free))
sys.exit(any(n < 0 for _, n in free))
PY
done
