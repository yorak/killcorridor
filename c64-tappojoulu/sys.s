; Tappojoulu – raster-IRQ ja zombien reitityskenttä (SPFA, aikaviipaloitu)
.include "zeropage.inc"
.ifndef BOT
.import _music_play
.endif
.import _snowbase, _snowbuf
.export _snow_step, _flow_n, _flow_sl, _flow_sh, _swap_pl
.export _closest, _pcx, _pcy, _pal, _cl_d
.importzp _pl
.import _pn
.import popa
.export _flow_pops, _flow_ovf, _irq_init, _frame_flag, _rnd, _seed, _fieldbg, _hudbg, _fscroll, _bordcol, _flow_start, _flow_run, _flow_cur, _flow_busy, _flow_reset

BEDROCK = 20
NCELLS  = 920
; sivurajoille kohdistetut taulukot (1 kt kukin), sama kuin main.c:ssä
MAPA  = $9800
HPA   = $9C00
FLA   = $A000
OCCA  = $A400
TVA   = $A800
DISTA = $AC00
DISTB = $B000
INQA  = $B400
ROUTEA = $C400                  ; aamun reittikenttä (route)

qlo = $BA00                     ; vapaata muistia C-pinon alla ($B800 on botin jono)
qhi = $BB00

.segment "DATA"
_flow_cur:  .word DISTA
_flow_busy: .byte 0
_flow_pops: .word 0
_flow_ovf:  .byte 0
_frame_flag:.byte 0
irqstate:   .byte 0
_seed:      .word $1234
_fieldbg:   .byte 0
_hudbg:     .byte 0
_fscroll:   .byte $18
_bordcol:   .byte 0
dsthi:      .byte >DISTB
qh:         .byte 0
qt:         .byte 0
fstate:     .byte 0
; lattioiden kulkukustannus (ruoho, kuoppa, piikkikuoppa, vesi, luola, raunio)
costtab:    .byte 1,3,3,2,1,1,1,1,1,1,1,1,1,1,1,1

; cc65 asettaa C-pinon MAINin loppuun ($9800) eli kasvamaan muuttujien päälle: siirretään vapaaseen muistiin.
; Kutsutaan kerran mainin alussa, kun pinossa ei ole mitään säilytettävää.
.import __ZPGM_START__
.export _stack_init
.segment "BSS"
budget:     .res 1
_flow_n:    .res 1              ; lähtösoluja 1-4: pelaajien ruudut tai kentän keskusta
_flow_sl:   .res 4
_flow_sh:   .res 4
_pcx:       .res 4              ; pelaajien ruudut
_pcy:       .res 4
_pal:       .res 4              ; 1 = kentällä
_cl_d:      .res 1
clx:        .res 1
cly:        .res 1
.segment "CODE"
_stack_init:
        lda #<$C000
        sta sp
        lda #>$C000
        sta sp+1
        rts

nmi:    rti

; ---------------- raster-IRQ: kaksi jakoa ----------------
; rivi 68 (pelikentän 1. rivi = peruskallio peittää värinvaihdon): kentän tausta + vieritys
; rivi 250: HUD-tausta, frame_flag, musiikki. CIA-IRQ pois, KERNAL-ROM pois: omat vektorit sen alla.
_irq_init:
        sei
        lda #$35                ; vain I/O näkyvissä, muu on RAMia
        sta 1
        lda #0                  ; nollasivu tyhjäksi muuttujille: KERNAL on kirjoittanut siihen
        ldx #<__ZPGM_START__
@z:     sta 0,x
        inx
        bne @z
        lda #<nmi               ; RESTORE-näppäin
        sta $fffa
        lda #>nmi
        sta $fffb
        lda #$7f
        sta $dc0d
        lda $dc0d
        lda #<irq
        sta $fffe
        lda #>irq
        sta $ffff
        lda #$1b                ; kuva päälle (sys_init sammutti)
        sta $d011
        lda #250
        sta $d012
        lda #0
        sta irqstate
        lda #$01
        sta $d01a
        lda #$ff
        sta $d019
        cli
        rts
irq:
        pha
        txa
        pha
        tya
        pha
        lda #$ff
        sta $d019
        lda irqstate
        bne irqbot
        lda _fieldbg
        sta $d021
        lda _fscroll
        sta $d016
        lda #250
        sta $d012
        lda #1
        sta irqstate
irqend: pla
        tay
        pla
        tax
        pla
        rti
irqbot:   lda _hudbg
        sta $d021
        lda #$18
        sta $d016
        lda _bordcol
        sta $d020
        lda #68
        sta $d012
        lda #0
        sta irqstate
        lda #1
        sta _frame_flag
.ifndef BOT
        jsr _music_play
.endif
        jmp irqend

; ---------------- u8 rnd(void): 16-bit Galois LFSR ----------------
_rnd:
        ldx #8
        lda _seed
@l:     asl
        rol _seed+1
        bcc @n
        eor #$39
@n:     dex
        bne @l
        sta _seed
        ldx #0
        rts

; ---------------- void flow_reset(void) ----------------
_flow_reset:
        ldx #0
        lda #$ff
@f:     sta DISTA,x
        sta DISTA+$100,x
        sta DISTA+$200,x
        sta DISTA+$300,x
        sta DISTB,x
        sta DISTB+$100,x
        sta DISTB+$200,x
        sta DISTB+$300,x
        inx
        bne @f
        lda #<DISTA
        sta _flow_cur
        lda #>DISTA
        sta _flow_cur+1
        lda #>DISTB
        sta dsthi
        lda #0
        sta _flow_busy
        rts

; ---------------- void flow_start(void) ----------------
; lähtösolut ovat taulukoissa flow_sl/sh (flow_n kpl); täyttö ja laskenta tapahtuvat flow_runissa paloina
_flow_start:
        lda _flow_cur+1
        cmp #>DISTA
        bne @a
        lda #>DISTB
        bne @s
@a:     lda #>DISTA
@s:     sta dsthi
        lda #0
        sta fstate
        sta _flow_pops
        sta _flow_pops+1
        sta _flow_ovf
        lda #1
        sta _flow_busy
        rts

; RELAX: naapuri y-siirtymällä (ptr = kanta + c - 40)
.macro RELAX yo
.local skip
        ldy #yo
        lda (ptr1),y
        cmp #BEDROCK
        beq skip
        lda tmp2
        cmp (ptr3),y
        bcs skip
        sta (ptr3),y
        lda (ptr4),y
        bne skip
        lda #1
        sta (ptr4),y
        ldx qt
        clc
        lda ptr1
        adc #yo
        sta qlo,x
        lda tmp3
        adc #0
        sta qhi,x
        inx
        cpx qh
        bne :+
        inc _flow_ovf
        bne skip
:       stx qt
skip:
.endmacro

; ---------------- unsigned char __fastcall__ flow_run(unsigned char budget) ----------------
_flow_run:
        sta budget
        lda fstate
        cmp #5
        bne :+
        jmp fr_loop
:       cmp #4
        beq fr_init
        ; täytä yksi sivu: dist=255, inq=0
        clc
        adc dsthi
        sta ptr3+1
        lda fstate
        clc
        adc #>INQA
        sta ptr4+1
        lda #0
        sta ptr3
        sta ptr4
        ldy #0
fr_fl:    lda #$ff
        sta (ptr3),y
        lda #0
        sta (ptr4),y
        iny
        bne fr_fl
        inc fstate
        lda #0
        ldx #0
        rts
fr_init:  ; jokainen lähtösolu: dist=0, inq=1, jonoon (sama solu vain kerran)
        ldy #0
        sty qh
        sty qt
        sty ptr3
        sty ptr4
        ldx #0
@src:   lda _flow_sh,x
        clc
        adc dsthi
        sta ptr3+1
        lda _flow_sh,x
        clc
        adc #>INQA
        sta ptr4+1
        ldy _flow_sl,x
        lda (ptr3),y
        beq @dup
        lda #0
        sta (ptr3),y
        lda #1
        sta (ptr4),y
        tya
        ldy qt
        sta qlo,y
        lda _flow_sh,x
        sta qhi,y
        inc qt
@dup:   inx
        cpx _flow_n
        bne @src
        lda #5
        sta fstate
fr_loop:  ldx qh
        cpx qt
        bne fr_pop
        ; valmis: vaihda luettava kenttä
        lda #0
        sta _flow_cur
        lda dsthi
        sta _flow_cur+1
        lda #0
        sta _flow_busy
        lda #1
        ldx #0
        rts
fr_pop:   inc _flow_pops
        bne fr_pp
        inc _flow_pops+1
fr_pp:    sec
        lda qlo,x
        sbc #40
        sta ptr1
        sta ptr3
        sta ptr4
        lda qhi,x
        sbc #0
        sta tmp3
        inx
        stx qh
        clc
        adc #>MAPA
        sta ptr1+1
        lda tmp3
        adc dsthi
        sta ptr3+1
        lda tmp3
        adc #>INQA
        sta ptr4+1
        ldy #40
        lda #0
        sta (ptr4),y
        lda (ptr1),y
        cmp #16
        bcs fr_solid
        tax
        lda costtab,x
        jmp fr_cost
fr_solid: lda ptr1
        sta ptr2
        lda tmp3
        clc
        adc #>HPA
        sta ptr2+1
        lda (ptr2),y
        lsr
        clc
        adc #16
        cmp #64
        bcc fr_cost
        lda #63
fr_cost:  clc
        adc (ptr3),y
        bcc fr_ok1
        jmp fr_next
fr_ok1: cmp #255
        bne fr_ok2
        jmp fr_next
fr_ok2: sta tmp2
        RELAX 0
        RELAX 39
        RELAX 41
        RELAX 80
fr_next:  dec budget
        beq fr_out
        jmp fr_loop
fr_out:   lda #0
        ldx #0
        rts

; ---------------- sisälmysten fysiikka (spritet 4-6) ----------------
; palauttaa bittimaskin sisälmyksistä, jotka laskeutuivat lopullisesti tässä ruudussa
.export _gxl, _gxh, _gyl, _gyh, _gzl, _gzh, _gvxl, _gvxh, _gvyl, _gvyh, _gvzl, _gvzh, _glife, _gib_phys
.import _msbx
.segment "BSS"
_gxl:   .res 3
_gxh:   .res 3
_gyl:   .res 3
_gyh:   .res 3
_gzl:   .res 3
_gzh:   .res 3
_gvxl:  .res 3
_gvxh:  .res 3
_gvyl:  .res 3
_gvyh:  .res 3
_gvzl:  .res 3
_gvzh:  .res 3
_glife: .res 3
gres:   .res 1
gtx:    .res 1
gmsb:   .res 1
.segment "RODATA"
gbit:   .byte 1,2,4
spbit:  .byte 16,32,64
spnbit: .byte $ef,$df,$bf
.segment "CODE"
_gib_phys:
        lda #0
        sta gres
        ldx #0
@loop:  lda _glife,x
        bne @live
        jmp @next
@live:  dec _glife,x
        bne @alive
        lda $d015
        and spnbit,x
        sta $d015
        lda gres
        ora gbit,x
        sta gres
        jmp @next
@alive: lda _gvzl,x
        ora _gvzh,x
        ora _gzl,x
        ora _gzh,x
        bne @phys
        jmp @next
@phys:  clc
        lda _gxl,x
        adc _gvxl,x
        sta _gxl,x
        lda _gxh,x
        adc _gvxh,x
        sta _gxh,x
        clc
        lda _gyl,x
        adc _gvyl,x
        sta _gyl,x
        lda _gyh,x
        adc _gvyh,x
        sta _gyh,x
        clc
        lda _gzl,x
        adc _gvzl,x
        sta _gzl,x
        lda _gzh,x
        adc _gvzh,x
        sta _gzh,x
        sec
        lda _gvzl,x
        sbc #48
        sta _gvzl,x
        lda _gvzh,x
        sbc #0
        sta _gvzh,x
        lda _gzh,x
        bpl @pos
        ; osui maahan
        lda #0
        sta _gzl,x
        sta _gzh,x
        clc
        lda _gvzl,x
        adc #200
        lda _gvzh,x
        adc #0
        bpl @stop
        ; pomppu: vz = -(vz >> 2), vx >>= 1, vy >>= 1
        lda _gvzh,x
        cmp #$80
        ror _gvzh,x
        ror _gvzl,x
        lda _gvzh,x
        cmp #$80
        ror _gvzh,x
        ror _gvzl,x
        sec
        lda #0
        sbc _gvzl,x
        sta _gvzl,x
        lda #0
        sbc _gvzh,x
        sta _gvzh,x
        lda _gvxh,x
        cmp #$80
        ror _gvxh,x
        ror _gvxl,x
        lda _gvyh,x
        cmp #$80
        ror _gvyh,x
        ror _gvyl,x
        jmp @pos
@stop:  lda #0
        sta _gvzl,x
        sta _gvzh,x
        sta _gvxl,x
        sta _gvxh,x
        sta _gvyl,x
        sta _gvyh,x
@pos:   ; rajat
        lda _gxh,x
        cmp #200
        bcc @x1
        lda #2
        sta _gxh,x
@x1:    cmp #158
        bcc @x2
        lda #157
        sta _gxh,x
@x2:    cmp #2
        bcs @x3
        lda #2
        sta _gxh,x
@x3:    lda _gyh,x
        cmp #220
        bcc @y1
        lda #0
        sta _gyh,x
@y1:    cmp #184
        bcc @y2
        lda #183
        sta _gyh,x
@y2:    ; X = 20 + 2*xh
        lda #0
        sta gmsb
        lda _gxh,x
        asl
        rol gmsb
        clc
        adc #20
        sta gtx
        lda gmsb
        adc #0
        sta gmsb
        txa
        asl
        tay
        lda gtx
        sta $d008,y
        lda _gyh,x
        clc
        adc #63
        sec
        sbc _gzh,x
        sta $d009,y
        lda _msbx
        and spnbit,x
        ldy gmsb
        beq @m0
        ora spbit,x
@m0:    sta _msbx
@next:  inx
        cpx #3
        beq @done
        jmp @loop
@done:  lda gres
        ldx #0
        rts

; ---------------- zombien askellus: ajastimet ja naapurihaku ----------------
.export _zdec, _zready, _nready, _zscan
.exportzp _zs_c, _zs_k, _zs_bn, _zs_cd, _zs_r
.import _zlist, _ztm, _nz
FL_PBOX = 64
FL_PATH = 8
.segment "BIGBSS"               ; nollaamaton
_zready: .res 40
.segment "BSS"
_nready: .res 1
.segment "ZPG": zeropage
_zs_c:   .res 2
_zs_k:   .res 1
_zs_bn:  .res 2
_zs_cd:  .res 1
_zs_r:   .res 1                  ; 1 = seuraa aamun reittiä
zc40:    .res 2
zbd:     .res 1
zby:     .res 1
zcnt:    .res 1
ztmp:    .res 1
.segment "RODATA"
yoff:    .byte 0, 80, 39, 41
.segment "CODE"
; u8 zdec(void): vähentää ajastimia, kerää valmiit zready[]:hin
_zdec:
        lda #0
        sta _nready
        ldy #0
@l:     cpy _nz
        bcs @done
        ldx _zlist,y
        dec _ztm,x
        bne @n
        txa
        ldx _nready
        sta _zready,x
        inc _nready
@n:     iny
        bne @l
@done:  lda _nready
        ldx #0
        rts

; u8 zscan(void): 0=hyökkää pelaajaan 1=liiku zs_bn 2=seinä zs_bn 3=jumissa 4=ei reittiä
_zscan:
        sec
        lda _zs_c
        sbc #40
        sta zc40
        lda _zs_c+1
        sbc #0
        sta zc40+1
        lda zc40
        sta ptr1
        sta ptr2
        sta ptr3
        sta ptr4
        lda zc40+1
        clc
        adc #>MAPA
        sta ptr1+1
        lda zc40+1
        clc
        adc #>FLA
        sta ptr2+1
        lda zc40+1
        clc
        adc #>OCCA
        sta ptr3+1
        lda _flow_cur+1
        ldx _zs_r
        beq :+
        lda #>ROUTEA
:       clc
        adc zc40+1
        sta ptr4+1
        ; pelaaja vieressä?
        ldx #3
@pb:    ldy yoff,x
        lda (ptr2),y
        and #FL_PBOX
        beq :+
        jmp @attack
:       dex
        bpl @pb
        ; paras naapuri
        ldy #40
        lda (ptr4),y
        sta _zs_cd
        lda #255
        sta zbd
        lda #40
        sta zby
        ; reitillä: piirretty ruutu alamäkeen, jos sellainen on vieressä
        lda _zs_r
        beq @norm
        ldx #3
@rl:    ldy yoff,x
        lda (ptr2),y
        and #FL_PATH
        beq @rn
        lda (ptr4),y
        cmp _zs_cd
        bcs @rn
        cmp zbd
        bcs @rn
        sta zbd
        sty zby
@rn:    dex
        bpl @rl
        lda zbd
        cmp #255
        bne @have
@norm:  ldx _zs_k
        lda #4
        sta zcnt
@bl:    ldy yoff,x
        lda (ptr4),y
        cmp zbd
        bcs @bn
        sta ztmp
        lda (ptr1),y
        cmp #BEDROCK
        beq @bn
        cmp #16
        bcc @open
        ; seinä: kenttä ei sisällä sen omaa hintaa (hp/2+16, enint. 63), joten lisää se
        lda ptr1+1
        pha
        adc #(>HPA)-(>MAPA)-1   ; C=1
        sta ptr1+1
        lda (ptr1),y
        lsr
        clc
        adc #16
        cmp #64
        bcc :+
        lda #63
:       clc
        adc ztmp
        bcc :+
        lda #254
:       sta ztmp
        pla
        sta ptr1+1
        lda ztmp
        cmp zbd
        bcs @bn
@open:  lda ztmp
        sta zbd
        sty zby
@bn:    inx
        txa
        and #3
        tax
        dec zcnt
        bne @bl
        lda zbd
        cmp #255
        beq @none
        ldx _zs_r
        beq @have
        ; reitin vierellä ei alamäkeä (päivällä rakennettu este): muuten kulkisi edestakaisin ikuisesti
        cmp _zs_cd
        bcc @have
@none:  lda #4
        ldx #0
        rts
@attack:
        lda #0
        ldx #0
        rts
@have:  ldy zby
        lda (ptr3),y
        beq @free
        ; varattu: vapaa alamäki?
        lda _zs_k
        eor #2
        tax
        lda #4
        sta zcnt
@al:    ldy yoff,x
        lda (ptr3),y
        bne @an
        lda (ptr1),y
        cmp #16
        bcs @an
        lda (ptr2),y
        and #FL_PBOX
        bne @an
        lda (ptr4),y
        cmp _zs_cd
        beq @ok
        bcs @an
@ok:    sty zby
        jmp @move
@an:    inx
        txa
        and #3
        tax
        dec zcnt
        bne @al
        jsr setbn               ; kuka tukkii (zby on yhä paras naapuri)
        lda #3
        ldx #0
        rts
@free:  lda (ptr1),y
        cmp #16
        bcc @move
        jsr setbn
        lda #2
        ldx #0
        rts
@move:  jsr setbn
        lda #1
        ldx #0
        rts
setbn:  clc
        lda zc40
        adc zby
        sta _zs_bn
        lda zc40+1
        adc #0
        sta _zs_bn+1
        rts

; ---------------- void __fastcall__ snow_step(u8 wind): lumihiutaleet alas (ja tuulella oikealle) ----------------
; pohjat ovat gfx.py:n SNOWY-järjestyksessä
.macro SNOWOUT base, flakes, code
        lda _snowbase+base*8,x
        ora _snowbuf+flakes*8,x
        sta $C800+code*8,x
.endmacro
.macro SHIFTC base
        lda _snowbuf+base+7
        pha
        ldx #6
:       lda _snowbuf+base,x
        sta _snowbuf+base+1,x
        dex
        bpl :-
        pla
        sta _snowbuf+base
.endmacro
_snow_step:
        sta tmp1
        SHIFTC 0
        SHIFTC 8
        SHIFTC 16
        lda tmp1
        beq sn_out
        ldx #23
sn_w:   lda _snowbuf,x
        beq :++                 ; suurin osa riveistä on tyhjiä
        lsr
        lsr
        bcc :+
        ora #$C0                ; hiutale on aina kokonainen pikselipari
:       sta _snowbuf,x
:       dex
        bpl sn_w
sn_out: ldx #7
sn_o:   SNOWOUT 0, 0, 64        ; lumi
        SNOWOUT 1, 1, 65
        SNOWOUT 2, 2, 66
        SNOWOUT 3, 0, 35        ; veriroiske
        SNOWOUT 4, 1, 36
        SNOWOUT 5, 2, 37
        SNOWOUT 6, 0, 67        ; verilammikko
        SNOWOUT 7, 1, 68
        SNOWOUT 8, 2, 69
        SNOWOUT 9, 0, 94        ; raunio
        SNOWOUT 10, 1, 95       ; raunio+veri
        SNOWOUT 11, 0, 30       ; verta yltympäriinsä
        SNOWOUT 12, 1, 31
        dex
        bmi :+
        jmp sn_o
:       rts

; ---------------- void __fastcall__ swap_pl(u8 k): vaihtaa pelaajien tilat (pl <-> pn[k - 1]), k = 1-3 ----------------
PLSIZE = 33                     ; sizeof(Player), main.c tarkistaa
.macro SWAPPL n
        .repeat PLSIZE, j       ; auki kirjoitettuna: kaksi kertaa ruudussa jokaiselle paitsi pelaajalle 1
        ldy _pl+j
        lda _pn+n*PLSIZE+j
        sta _pl+j
        sty _pn+n*PLSIZE+j
        .endrepeat
        rts
.endmacro
_swap_pl:
        cmp #2
        bne :+
        jmp sw2
:       bcc :+
        jmp sw3
:       SWAPPL 0
sw2:    SWAPPL 1
sw3:    SWAPPL 2

; ---------------- u8 __fastcall__ closest(u8 cx, u8 cy): lähin kentällä oleva pelaaja, etäisyys cl_d:hen ----------------
_closest:
        sta cly
        jsr popa
        sta clx
        ldy #0
        lda #255
        sta _cl_d
        ldx #3                  ; tasatilanteessa pienin numero voittaa
@l:     lda _pal,x
        beq @n
        sec
        lda _pcx,x
        sbc clx
        bcs :+
        eor #$ff
        adc #1
:       sta tmp1
        sec
        lda _pcy,x
        sbc cly
        bcs :+
        eor #$ff
        adc #1
:       cmp tmp1
        bcs :+
        lda tmp1
:       cmp _cl_d
        beq @t
        bcs @n
@t:     sta _cl_d
        txa
        tay
@n:     dex
        bpl @l
        tya
        ldx #0
        rts


; ---------------- void read_adapter(void): käyttäjäportin sovittimen ohjaimet 3 ja 4 adj[]:hin (main.c) ----------------
.export _read_adapter, _adj
.segment "BSS"
_adj:    .res 2
.segment "CODE"
_read_adapter:
        lda #$80                ; PB7 = 1: ohjain 3, tuli PB4
        sta $dd01
        lda $dd01
        eor #$ff
        and #$1f
        sta _adj
        lda #0                  ; PB7 = 0: ohjain 4, tuli PB5
        sta $dd01
        lda $dd01
        eor #$ff
        tax
        and #$0f
        sta _adj+1
        txa
        and #$20
        lsr
        ora _adj+1
        sta _adj+1
        rts
