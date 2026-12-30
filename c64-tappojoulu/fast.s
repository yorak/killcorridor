; Tappojoulu – kuumat silmukat konekielellä: ruudun piirto, väliaikaiset merkit, luotirata, pelaajan liike
.include "zeropage.inc"
.import pusha, pushax
.import _zhurt, _destroy_cell, _explode_q, _bed_over
.import _grasscol, _sl_tile, _zc, _msbx, _pcx, _pcy, _pn, _zlist, _nz
.exportzp _pl, _pi, _frame, _dc, _phase, _tac, _tach, _tacl, _d_ch, _d_cl, _ray_s
.export _draw, _drawc, _tmp_put, _tmp_update, _tmp_clear, _ray, _move, _calc_pbox, _share_pbox, _alert, _cool, _zset_ch, _pl_cell, _pl_sprite

; Player-rakenteen kentät (main.c)
PX = 0
PY = 2
PC = 4
PBOX = 6
SIG = 14
PDIR = 18
PINV = 20
HEAT = 22
OVERH = 23
ON = 30
GUN = 31
PLSIZE = 33

MAPH = $98                      ; taulukoiden yläsivut, kaikki 1 kt:n rajalla
HPH  = $9C
FLH  = $A0
OCCH = $A4
TVH  = $A8
ZT  = $BC80                     ; BZ(n) main.c:ssä
ZH  = ZT+36
ZCH = ZT+72
ZFR = ZT+108
ZFC = ZT+144
ZX  = ZT+180
ZY  = ZT+216
ZR  = ZT+252
G_SHOT = 1
FL_PBOX = 64
T_GIANT = 4
G_ROCKET = 3
NTMP = 32
TAL = $BC00                     ; kaksi puskuria: ruudun ala- ja ylätavut
TAH = $BC20
TBL = $BC40
TBH = $BC60

.segment "ZPG": zeropage
_pl:    .res 33                 ; käsiteltävä pelaaja, sizeof(Player)
_pi:    .res 1
_phase: .res 1
_frame: .res 2
_dc:    .res 2
_tac:   .res 2
_tach:  .res 1
_tacl:  .res 1
_d_ch:  .res 1
_d_cl:  .res 1
p1:     .res 2
p2:     .res 2
df:     .res 1
rc:     .res 2                  ; luotirata: ruutu, seuraava ruutu
rpm:    .res 2                  ; map- ja occ-osoitin ruutuun radan yläpuolella
rpo:    .res 2
rs0:    .res 1                  ; radan viereiset ruudut
rs1:    .res 1
roff:   .res 2
ro:     .res 1
rch:    .res 1
rmax:   .res 1
rpier:  .res 1
rdmg:   .res 1
rgun:   .res 1
_ray_s: .res 1                  ; montako ruutua viimeisin rata eteni
bx:     .res 2                  ; runko: keskipiste ja sen peittämät sarakkeet ja rivit
x0:     .res 1
x1:     .res 1
r0:     .res 1
r1:     .res 1
nx:     .res 2
nc0:    .res 1                  ; uuden paikan ruudut liikkeen suunnassa
nc1:    .res 1
oc0:    .res 1                  ; vanhan paikan ruudut liikkeen suunnassa
oc1:    .res 1
k0:     .res 1                  ; tällä poikittaisella ruutuparilla on jo törmätty
k1:     .res 1
mt:     .res 1
ax:     .res 1                  ; alert: ampujan ruutu, suunta, matka radan suuntaan ja sivuun
ay:     .res 1
adx:    .res 1
ady:    .res 1
aa:     .res 1
ak:     .res 1

.segment "BSS"
tcur:   .res 1
ntmpa:  .res 1
ntmpb:  .res 1

.segment "RODATA"
tch:    .byte 64,70,73,75,77,94,0,0,0,0,0,0,0,0,0,0,80,83,86,89,78
tcl:    .byte 9,8,9,11,8,9,0,0,0,0,0,0,0,0,0,0,9,13,15,15,8
half:   .byte 60,30,60          ; T_ROCK, T_TREE, T_BLOCK: tätä heikompi näyttää vaurioituneelta
zcol:   .byte 8+4, 8+5, 8+3, 8+1, 8+4
gch:    .byte 141,142,143,252,253,254   ; Suurkrampus
gchr:   .byte 0,92,93,136       ; pyssy maassa
dofl:   .byte <1,<41,<40,<39,<(-1),<(-41),<(-40),<(-39)
dofh:   .byte 0,0,0,0,$ff,$ff,$ff,$ff
ddx:    .byte 1,1,0,$ff,$ff,$ff,0,1
ddy:    .byte 0,1,1,1,0,$ff,$ff,$ff
zhalf:  .byte 2,1,7,3,15        ; ZHP / 2: tällä kunnolla hirviö näyttää haavoittuneelta
trch:   .byte 96,99,97,98,96,99,97,98
grange: .byte 14,7,14,12        ; pyssyt: main.c:n GRANGE on sama
gpierce:.byte 3,2,2,1
gdmg:   .byte 1,2,1,0
rowl:   .repeat 23, i
        .byte <(i*40)
        .endrepeat
rowh:   .repeat 23, i
        .byte MAPH + >(i*40)
        .endrepeat
trya:   .byte <(-1),1,<(-2),2   ; liukuminen kohti käytävää: koe ja siirtymä
tryah:  .byte $ff,0,$ff,0
tryb:   .byte <(-1),1,<(-1),1
trybh:  .byte $ff,0,$ff,0
edge:   .byte 3,<(-3),3,<(-3)   ; etureuna keskipisteestä: ruutu vaihtuu, kun (p + edge) & 7 = 0
sbit:   .byte 1,2,4,8,16,32,64,128

.segment "CODE"
; ---------------- void __fastcall__ draw(u16 c), void drawc(void): ruutu dc näytölle ----------------
_draw:  sta _dc
        stx _dc+1
_drawc:
        lda _dc
        sta p1
        lda _dc+1
        ora #OCCH
        sta p1+1
        ldy #0
        lda (p1),y
        beq @cell
        tax                     ; hirviö o = x - 1
        lda ZT-1,x
        cmp #T_GIANT
        beq @giant
        tay
        lda zcol,y
        sta _d_cl
        lda ZCH-1,x
        jmp @store
@giant: dex
        txa
        asl
        tay
        sec
        lda _dc
        sbc _zc,y               ; 0, 1, 40 tai 41
        cmp #40
        bcc :+
        sbc #38
        ldy ZFR,x
        beq :+
        clc
        adc #2
:       tay
        lda #8+4
        sta _d_cl
        lda ZH,x
        cmp #15
        bcs :+
        lda #8+7                ; puolikuollut: keltainen
        sta _d_cl
:       lda gch,y
        jmp @store
@cell:  lda p1+1
        eor #OCCH ^ FLH
        sta p1+1
        lda (p1),y
        ldx _phase
        dex
        beq :+
        and #$f7                ; reitti näkyy vain päivällä
:       sta df
        lda p1+1
        eor #FLH ^ MAPH
        sta p1+1
        lda (p1),y
        bne @tile
        ; lattia
        lda _grasscol
        sta _d_cl
        lda p1+1
        eor #MAPH ^ TVH
        sta p1+1
        lda df
        and #2+4+8+128+1
        bne @thing
        lda (p1),y
        clc
        adc #64
        jmp @store
@thing: and #2
        beq :+
        lda #8+7
        sta _d_cl
        lda #91
        jmp @store
:       lda df
        bpl :+
        lda #4
        sta _d_cl
        lda p1+1
        eor #TVH ^ HPH
        sta p1+1
        lda (p1),y
        tax
        lda gchr,x
        jmp @store
:       and #4
        beq :+
        lda #8+1
        sta _d_cl
        lda #137
        jmp @store
:       lda df
        and #8
        beq :+
        lda #8+2
        sta _d_cl
        lda #62
        jmp @store
:       lda df
        and #32
        beq :+
        lda (p1),y
        and #1
        adc #30                 ; C = 0
        jmp @store
:       lda df
        and #16
        cmp #16                 ; C = lammikko
        lda (p1),y
        bcc :+
        adc #67-1
        jmp @store
:       adc #35
        bne @store
@tile:  tax
        lda tcl,x
        sta _d_cl
        cpx #16
        bcs @solid
        lda df
        cpx #1                  ; T_PIT
        bne @spk
        and #8
        beq :+
        lda #72
        bne @store
:       lda df
        lsr
        lda #70
        adc #0
        bne @store
@spk:   lsr                     ; C = verta
        bcc @plain
        cpx #2                  ; T_SPIKE
        beq :+
        cpx #5                  ; T_RUBBLE
        bne @plain
        lda #95                 ; valkoinen, jotta lumi näkyy
        bne @store
:       lda p1+1
        eor #MAPH ^ HPH
        sta p1+1
        lda (p1),y
        cmp #1
        bne :+
        lda #8+4                ; melkein täynnä ruumiita
        sta _d_cl
:       lda tch,x
        clc
        adc #1
        bne @store
@solid: lda df
        and #8
        beq :+
        lda #8+2
        sta _d_cl
        lda #79
        bne @store
:       cpx #19                 ; T_LIT ja T_BEDROCK sellaisinaan
        bcs @plain
        lda df
        lsr
        bcc :+
        lda tch,x
        adc #1                  ; C=1: +2
        bne @store
:       lda p1+1
        eor #MAPH ^ HPH
        sta p1+1
        lda (p1),y
        cmp half-16,x
        lda tch,x
        bcs @store
        adc #1
        bne @store
@plain: lda tch,x
@store: sta _d_ch
        lda _sl_tile
        beq put
        jsr _bed_over           ; reen lava peittää
put:    clc
        lda _dc
        adc #$50
        sta p1
        lda _dc+1
        adc #$C0
        sta p1+1
        ldy #0
        lda _d_ch
        sta (p1),y
        lda p1+1
        eor #$18                ; $C0 -> $D8
        sta p1+1
        lda _d_cl
        sta (p1),y
        rts

; ---------------- väliaikaiset merkit: näkyvät kaksi ruutua, kaksi vuorottelevaa puskuria ----------------
; void tmp_put(void): merkki tach värillä tacl ruutuun tac. Täysi puskuri: ei piirretä, muuten merkki jäisi kentälle
_tmp_put:
        lda tcur
        bne @b
        ldx ntmpa
        cpx #NTMP
        beq tp_out
        inc ntmpa
        lda _tac
        sta TAL,x
        lda _tac+1
        sta TAH,x
        jmp @show
@b:     ldx ntmpb
        cpx #NTMP
        beq tp_out
        inc ntmpb
        lda _tac
        sta TBL,x
        lda _tac+1
        sta TBH,x
@show:  clc
        lda _tac
        adc #$50
        sta p1
        lda _tac+1
        adc #$C0
        sta p1+1
        ldy #0
        lda _tach
        sta (p1),y
        lda p1+1
        eor #$18
        sta p1+1
        lda _tacl
        sta (p1),y
tp_out: rts

_tmp_update:
        lda tcur
        eor #1
        sta tcur
        bne @b
@a:     ldx ntmpa
        beq tp_out
        dex
        stx ntmpa
        lda TAL,x
        sta _dc
        lda TAH,x
        sta _dc+1
        jsr _drawc
        jmp @a
@b:     ldx ntmpb
        beq tp_out
        dex
        stx ntmpb
        lda TBL,x
        sta _dc
        lda TBH,x
        sta _dc+1
        jsr _drawc
        jmp @b

_tmp_clear:
        lda #0
        sta ntmpa
        sta ntmpb
        rts

; ---------------- void __fastcall__ ray(u8 d): yksi luotirata suuntaan d ----------------
; Kentän reuna on aina T_BEDROCK, joten rata ei voi karata taulukon ulkopuolelle.
; Osuma tai läheltä piti: reittiä kulkeva hirviö (zr = 1) radalla tai sen vieressä kääntyy ampujan kimppuun.
; Rata katsoo samalla viereiset ruudut occ:sta, joten hinta ei riipu hirviöiden määrästä. Vino rata katsoo ylä- ja
; alapuolen kuten vaaka. Haulikon viuhkan hoitaa alert, joten silloin katsotaan vain rata itse.
; rpm ja rpo osoittavat ruutua radan yläpuolella (map ja occ), joten itse ruutu on kohdassa Y = 40.
.macro ALERTY yy
.local skip
        ldy yy
        lda (rpo),y
        beq skip
        tax
        lda #0
        sta ZR-1,x
skip:
.endmacro
_ray:
        tax
        lda dofl,x
        sta roff
        lda dofh,x
        sta roff+1
        lda trch,x
        sta rch
        ldy _pl+GUN
        sty rgun
        lda grange,y
        sta rmax
        lda gpierce,y
        sta rpier
        lda gdmg,y
        sta rdmg
        cpy #G_SHOT
        beq @mid
        txa
        ldx #0
        ldy #80
        and #3
        cmp #2
        bne :+
        ldx #39                 ; pystyrata: vasen ja oikea
        ldy #41
        bne :+
@mid:   ldx #40
        ldy #40
:       stx rs0
        sty rs1
        sec
        lda _pl+PC
        sta rc
        sbc #40
        sta rpm
        sta rpo
        lda _pl+PC+1
        sta rc+1
        sbc #0
        clc
        adc #MAPH
        sta rpm+1
        clc
        adc #OCCH-MAPH
        sta rpo+1
        lda #0
        sta _ray_s
        ALERTY rs0
        ALERTY rs1
@l:     jsr rstep
        ldy #40
        lda (rpm),y
        ldx rgun
        cpx #G_ROCKET
        beq @rocket
        cmp #20                 ; T_BEDROCK
        beq @out
        ldx ro
        bne @hit
        cmp #16
        bcs @wall
@trace: jsr setrc
        lda rch
        ldx #7
        jsr flash
@next:  inc _ray_s
        lda _ray_s
        cmp rmax
        bcc @l
        jsr rstep               ; vielä yksi ruutu kantaman takaa säikähtää
        lda rgun
        cmp #G_ROCKET
        beq @boom
@out:   rts
@boom:  lda rc
        ldx rc+1
        jsr pushax
        lda #2
        jsr pusha
        lda #1
        jmp _explode_q
@hit:   dex
        txa
        jsr pusha
        lda rdmg
        jsr _zhurt
        dec rpier
        bne @next
        rts
@wall:  pha
        jsr setrc
        pla
        cmp #19                 ; T_LIT
        bne :+
        lda rc
        ldx rc+1
        jmp _destroy_cell
:       lda #140
        ldx #8+7
        jmp flash
@rocket:                        ; osuma seinään räjähtää sen edessä, ettei rako jää välistä
        ldx ro
        bne @into
        cmp #16
        bcc @trace
        cmp #20
        beq @boom
@into:  jsr setrc
        jmp @boom

; seuraava ruutu: osoittimet, ro = occ, säikähdykset
rstep:  clc
        lda rpm
        adc roff
        sta rpm
        sta rpo
        lda rpm+1
        adc roff+1
        sta rpm+1
        clc
        adc #OCCH-MAPH
        sta rpo+1
        ALERTY rs0
        ALERTY rs1
        ldy #40
        lda (rpo),y
        sta ro
        beq :+
        tax
        lda #0
        sta ZR-1,x
:       rts
setrc:  clc                     ; rc = ruutu, jossa rata on
        lda rpm
        adc #40
        sta rc
        lda rpm+1
        adc #0
        and #3
        sta rc+1
        rts
flash:  sta _tach
        stx _tacl
        lda rc
        sta _tac
        lda rc+1
        sta _tac+1
        jmp _tmp_put

; ---------------- pelaajan liike: 6x6-runko, keskipiste (px, py) ----------------
; sarakkeet x0-x1 kun keskipiste on bx
cols:   sec
        lda bx
        sbc #3
        tay
        lda bx+1
        sbc #0
        lsr
        tya
        ror
        lsr
        lsr
        sta x0
        clc
        lda bx
        adc #2
        tay
        lda bx+1
        adc #0
        lsr
        tya
        ror
        lsr
        lsr
        sta x1
        rts
; rivit r0-r1 kun keskipiste on A
rows:   sec
        sbc #3
        tay
        lsr
        lsr
        lsr
        sta r0
        tya
        clc
        adc #5
        lsr
        lsr
        lsr
        sta r1
        rts
; C=0 jos ruudut x0-x1 x r0-r1 ovat vapaat
bfree:  ldx r0
        jsr @row
        bcs @bad
        ldx r1
        cpx r0
        beq @ok
@row:   lda rowl,x
        sta p1
        sta p2
        lda rowh,x
        sta p1+1
        clc
        adc #OCCH-MAPH
        sta p2+1
        ldy x0
        lda (p1),y
        cmp #16
        bcs @bad
        lda (p2),y
        bne @occ
        ldy x1
        cpy x0
        beq @ok
        lda (p1),y
        cmp #16
        bcs @bad
        lda (p2),y
        bne @occ
@ok:    clc
        rts
@occ:   sec
@bad:   rts

; ---------------- void __fastcall__ move(u8 d): pikseli suuntaan 0 = x+, 1 = x-, 2 = y+, 3 = y- ----------------
; Jos edessä on este, liu'utaan kohti käytävää. Sama poikittainen ruutupari antaisi saman törmäyksen,
; joten sitä ei tutkita uudelleen. Seitsemän pikseliä kahdeksasta etureuna pysyy samoissa ruuduissa, ja omat ruudut
; ovat aina vapaat (niihin ei voi rakentaa eikä kävellä), joten silloin ei ole mitään tarkistettavaa.
_move:  tax
        lda _pl+PX
        cpx #2
        bcc :+
        lda _pl+PY
:       clc
        adc edge,x
        and #7
        beq @chk
        txa
        beq @xinc
        cmp #2
        bcc @xdec
        beq @yinc
        dec _pl+PY
        rts
@xinc:  inc _pl+PX
        bne :+
        inc _pl+PX+1
:       rts
@xdec:  lda _pl+PX
        bne :+
        dec _pl+PX+1
:       dec _pl+PX
        rts
@yinc:  inc _pl+PY
        rts
@chk:   txa
        cmp #2
        bcc @x
        jmp mvy
@x:     lsr                     ; C = suunta
        lda _pl+PX
        ldx _pl+PX+1
        bcs @xm
        adc #1
        bcc @xs
        inx
        bcs @xs
@xm:    sbc #1
        bcs @xs
        dex
@xs:    sta nx
        stx nx+1
        sta bx
        stx bx+1
        jsr cols
        lda _pl+PY
        jsr rows
        jsr bfree
        bcs @slide
        lda nx
        sta _pl+PX
        lda nx+1
        sta _pl+PX+1
        rts
@slide: lda x0
        sta nc0
        lda x1
        sta nc1
        lda r0
        sta k0
        lda r1
        sta k1
        lda _pl+PX
        sta bx
        lda _pl+PX+1
        sta bx+1
        jsr cols
        lda x0
        sta oc0
        lda x1
        sta oc1
        ldx #0
@t:     stx mt
        clc
        lda _pl+PY
        adc trya,x
        jsr rows
        lda r0
        cmp k0
        bne :+
        lda r1
        cmp k1
        beq @n
:       lda nc0
        sta x0
        lda nc1
        sta x1
        jsr bfree
        bcs @n
        ldx mt
        clc
        lda _pl+PY
        adc tryb,x
        jsr rows
        lda oc0
        sta x0
        lda oc1
        sta x1
        jsr bfree
        bcs @n
        ldx mt
        lda _pl+PY
        adc tryb,x              ; C=0
        sta _pl+PY
        rts
@n:     ldx mt
        inx
        cpx #4
        bne @t
        rts

mvy:    lsr
        lda _pl+PY
        bcs :+
        adc #1
        bne :++
:       sbc #1
:       sta nx
        jsr rows
        lda _pl+PX
        sta bx
        lda _pl+PX+1
        sta bx+1
        jsr cols
        jsr bfree
        bcs @slide
        lda nx
        sta _pl+PY
        rts
@slide: lda x0
        sta k0
        lda x1
        sta k1
        lda r0
        sta nc0
        lda r1
        sta nc1
        lda _pl+PY
        jsr rows
        lda r0
        sta oc0
        lda r1
        sta oc1
        ldx #0
@t:     stx mt
        clc
        lda _pl+PX
        adc trya,x
        sta bx
        lda _pl+PX+1
        adc tryah,x
        sta bx+1
        jsr cols
        lda x0
        cmp k0
        bne :+
        lda x1
        cmp k1
        beq @n
:       lda nc0
        sta r0
        lda nc1
        sta r1
        jsr bfree
        bcs @n
        ldx mt
        clc
        lda _pl+PX
        adc tryb,x
        sta bx
        lda _pl+PX+1
        adc trybh,x
        sta bx+1
        jsr cols
        lda oc0
        sta r0
        lda oc1
        sta r1
        jsr bfree
        bcs @n
        lda bx
        sta _pl+PX
        lda bx+1
        sta _pl+PX+1
        rts
@n:     ldx mt
        inx
        cpx #4
        bne @t
        rts

; ---------------- void calc_pbox(void): rungon alla olevat ruudut (pl.pbox) ja niiden FL_PBOX-merkit ----------------
_calc_pbox:
        lda _pl+PX
        sta bx
        lda _pl+PX+1
        sta bx+1
        jsr cols
        lda _pl+PY
        jsr rows
        ldy #0
        ldx #3
@l:     lda x0,x                ; vaihtuivatko sarakkeet tai rivit?
        cmp _pl+SIG,x
        beq :+
        sta _pl+SIG,x
        iny
:       dex
        bpl @l
        tya
        bne :+
        rts
:       ldy #0
        ldx #6
@clr:   lda _pl+PBOX,x
        sta p1
        lda _pl+PBOX+1,x
        ora #FLH
        sta p1+1
        lda (p1),y
        and #$ff-FL_PBOX
        sta (p1),y
        dex
        dex
        bpl @clr
        ldx r0
        ldy #0
        jsr @row
        ldx r1
        ldy #4
        jsr @row
        jmp _share_pbox
@row:   lda rowh,x
        eor #MAPH ^ FLH
        sta p1+1
        and #3
        sta p2+1
        lda rowl,x
        sta p1
        clc
        adc x0
        sta _pl+PBOX,y
        lda p2+1
        adc #0
        sta _pl+PBOX+1,y
        lda p1
        clc
        adc x1
        sta _pl+PBOX+2,y
        lda p2+1
        adc #0
        sta _pl+PBOX+3,y
        ldy x0
        lda (p1),y
        ora #FL_PBOX
        sta (p1),y
        ldy x1
        lda (p1),y
        ora #FL_PBOX
        sta (p1),y
        rts

; ---------------- void share_pbox(void): muiden kentällä olevien merkit takaisin (vuorolla oleva on pl:ssä) ----------------
_share_pbox:
        ldx #2*PLSIZE
        jsr @pl
        ldx #PLSIZE
        jsr @pl
        ldx #0
@pl:    lda _pn+ON,x
        cmp #1
        bne @out
        ldy #0
        .repeat 4, j
        lda _pn+PBOX+2*j,x
        sta p1
        lda _pn+PBOX+2*j+1,x
        ora #FLH
        sta p1+1
        lda (p1),y
        ora #FL_PBOX
        sta (p1),y
        .endrepeat
@out:   rts

; ---------------- void __fastcall__ zset_ch(u8 i): hirviön merkki ----------------
_zset_ch:
        tax
        ldy ZT,x
        tya
        asl
        asl
        asl
        adc #104                ; C=0
        sta mt
        lda zhalf,y
        cmp ZH,x                ; C=1: puolet kunnosta mennyt
        lda ZFC,x
        bcc :+
        ora #2
:       asl
        ora ZFR,x
        clc
        adc mt
        sta ZCH,x
        rts

; ---------------- void alert(void): haulikon viuhka ----------------
; Reittiä kulkeva hirviö kääntyy ampujan kimppuun, jos se on viuhkassa. Muut pyssyt hoitaa ray.
_alert: ldx _pl+PDIR
        lda ddx,x
        sta adx
        lda ddy,x
        sta ady
        ldx _pi
        lda _pcx,x
        sta ax
        lda _pcy,x
        sta ay
        lda #0
        sta ak
@l:     ldy ak
        cpy _nz
        bcs @done
        inc ak
        ldx _zlist,y
        lda ZR,x
        beq @l
        ; a = matka radan suuntaan, p = sivuun; suunta käännetään positiiviseksi
        lda ZX,x
        sec
        sbc ax
        bit adx
        bpl :+
        eor #$ff
        clc
        adc #1
:       sta aa
        lda ZY,x
        sec
        sbc ay
        bit ady
        bpl :+
        eor #$ff
        clc
        adc #1
:       ldy adx
        beq @vert
        ldy ady
        beq @got
        sec
        sbc aa                  ; vino rata
        jmp @got
@vert:  ldy aa
        sta aa
        tya
@got:   tay                     ; Y = p
        lda aa
        bmi @l
        lda _ray_s
        clc
        adc #1
        cmp aa
        bcc @l                  ; a > ray_s + 1
        tya
        bpl :+
        eor #$ff
        clc
        adc #1
:       cmp aa
        beq @turn
        bcs @l
@turn:  lda #0
        sta ZR,x
        beq @l
@done:  rts

; ---------------- void __fastcall__ cool(u8 fire): pyssyn jäähdytys ja suoja-ajan kulu yhdessä ruudussa ----------------
; Palauttaa 1, jos kuumuuspalkki muuttui (palkin yksikkö on 8 astetta).
_cool:  ldx _pl+PINV
        beq :+
        dec _pl+PINV
:       ldx _pl+HEAT
        beq @no
        tay                     ; Y = tuli
        lda _pl+HEAT
        dex
        beq @s
        lda _pl+OVERH
        bne @hot
        lda _pl+HEAT
        cpy #0
        bne @s
        dex
        jmp @s
@hot:   lda _pl+HEAT
        cpx #30
        bcs @s
        ldy #0
        sty _pl+OVERH
        stx _pl+HEAT
        beq @yes                ; väri vaihtuu
@s:     stx _pl+HEAT
        eor _pl+HEAT
        and #$f8
        bne @yes
@no:    lda #0
        tax
        rts
@yes:   lda #1
        ldx #0
        rts

; ---------------- void pl_cell(void): pelaajan keskipisteen ruutu pcx, pcy, pl.pc ----------------
_pl_cell:
        ldx _pi
        lda _pl+PY
        lsr
        lsr
        lsr
        sta _pcy,x
        tay
        lda _pl+PX+1
        lsr
        lda _pl+PX
        ror
        lsr
        lsr
        sta _pcx,x
        clc
        adc rowl,y
        sta _pl+PC
        lda rowh,y
        adc #0
        and #3
        sta _pl+PC+1
        rts

; ---------------- void __fastcall__ pl_sprite(u8 kuva): pelaajan sprite paikalleen ----------------
_pl_sprite:
        ldy _pi                 ; pelaajan k sprite on k
        sta $C3F8,y
        tya
        asl
        tax
        lda _pl+PY
        clc
        adc #57
        sta $D001,x
        clc
        lda _pl+PX
        adc #18
        sta $D000,x
        lda _pl+PX+1
        adc #0
        beq @lo
        lda _msbx
        ora sbit,y
        bne @s
@lo:    lda sbit,y
        eor #$ff
        and _msbx
@s:     sta _msbx
        lda $D015
        ora sbit,y
        sta $D015
        rts
