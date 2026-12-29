"""Soittaa yhden kappaleen pelin omalla soittimella ilman peliä ja tallentaa SID-kirjoitukset (dump, warp).
käyttö: tune.py <kappale> <sekuntia> <ulos.wav> [fast] [6581|8580] [dump]   (ilman dumpia WAV soiton tahdissa)
Tarvitsee vain cc65:n, x64sc:n ja Xvfb :99:n."""
import os, re, subprocess, sys, tempfile
G = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
ASM = '''
.import _music_start, _music_play, _music_fast
.import __BSS_RUN__
.export _slen
.segment "LOADADDR"
        .word $0801
.segment "STARTUP"
        .byte $0b,$08,$0a,0,$9e,"2061",0,0,0
        sei
        lda #$35
        sta 1
        lda #0
        sta $d011
        tax
@z:     sta __BSS_RUN__,x           ; muuttujat nollataan kuten pelissä
        inx
        bne @z
        lda #FAST
        sta _music_fast
        lda #SONG
        jsr _music_start
@w:     lda $d012               ; sama rasteririvi kuin pelin keskeytys
        cmp #250
        bne @w
        jsr _music_play
@e:     lda $d012
        cmp #250
        beq @e
        bne @w
.segment "DATA"
_slen:  .byte 0
'''
CFG = '''MEMORY { L: file=%O, start=$07FF, size=2; M: file=%O, start=$0801, size=$97FF; }
SEGMENTS { LOADADDR: load=L, type=ro; STARTUP: load=M, type=ro; CODE: load=M, type=ro; HI: load=M, type=ro;
RODATA: load=M, type=ro; DATA: load=M, type=rw; BSS: load=M, type=bss, define=yes; }'''


def render(name, secs, out, fast=False, model='6581', dump=False):
    names = re.findall(r"^    \('(\w+)',", open(G + '/music.py').read().split('SONGS = [')[1], re.M)
    with tempfile.TemporaryDirectory() as d:
        run = lambda *a: subprocess.run(a, cwd=d, check=True, stderr=subprocess.PIPE)
        run(sys.executable, G + '/music.py', d + '/musicdata.s')
        open(d + '/t.s', 'w').write(ASM); open(d + '/t.cfg', 'w').write(CFG)
        run('ca65', '-D', 'SONG=%d' % names.index(name), '-D', 'FAST=%d' % fast, 't.s')
        run('ca65', G + '/music.s', '-o', 'music.o'); run('ca65', 'musicdata.s')
        run('ld65', '-C', 't.cfg', '-o', 't.prg', 't.o', 'music.o', 'musicdata.o')
        subprocess.run(['x64sc', '-silent', '-default', *(['-warp'] if dump else []), '-sound', '-sounddev', 'dump' if dump else 'wav', '-soundarg', out,
                        '-sidenginemodel', '257' if model == '8580' else '256',
                        '-limitcycles', str(int((secs + 3) * 985248)), '-autostartprgmode', '1', '-autostart', d + '/t.prg'],
                       env=dict(os.environ, DISPLAY=':99'), stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)


if __name__ == '__main__':
    a = sys.argv
    render(a[1], float(a[2]), os.path.abspath(a[3]), 'fast' in a, '8580' if '8580' in a else '6581', 'dump' in a)
