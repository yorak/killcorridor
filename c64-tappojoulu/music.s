; Tappojoulu – pieni SID-musiikkisoitin (raster-IRQ kutsuu music_play kerran ruudussa)
; Ääni 0 on yhteinen äänitehosteiden kanssa: kun _slen[0] != 0, soitin ei kirjoita ääneen 0.
.export _music_start, _music_play, _music_speed, _music_song
.import _slen
.import freq_lo, freq_hi, ins_ad, ins_sr, ins_pw, ins_pwm, ins_wt, wt_ctrl, wt_note
.import pat_lo, pat_hi, so_lo, so_hi, song_speed, song_next

mptr  = $fb
mtmp  = $fd
mreg  = $fe

.segment "DATA"
_music_speed: .byte 4
_music_song:  .byte $ff
music_on:     .byte 0
mtick:        .byte 0
chain:        .byte $ff
endbyte:      .byte $ff
vreg:         .byte 0, 7, 14

.segment "BSS"
v_ordlo: .res 3
v_ordhi: .res 3
v_opos:  .res 3
v_patlo: .res 3
v_pathi: .res 3
v_dur:   .res 3
v_len:   .res 3
v_ins:   .res 3
v_note:  .res 3
v_trans: .res 3
v_wt:    .res 3
v_ctrl:  .res 3
v_pw:    .res 3
v_pwl:   .res 3
v_pwm:   .res 3
v_on:    .res 3

.segment "CODE"

; ---------------- void __fastcall__ music_start(u8 song) ----------------
_music_start:
        php
        sei
        jsr mstart
        plp
        rts

mstart:
        sta _music_song
        cmp #$ff
        bne @go
        lda #0
        sta music_on
        ldx #2
@sl:    lda #0
        sta v_on,x
        jsr gateoff
        dex
        bpl @sl
        rts
@go:    tay
        lda song_speed,y
        sta _music_speed
        lda song_next,y
        sta chain
        lda #0
        sta mtick
        ; idx = song*3
        tya
        sta mtmp
        asl
        adc mtmp
        tay
        ldx #0
@vl:    lda so_lo,y
        sta v_ordlo,x
        lda so_hi,y
        sta v_ordhi,x
        lda #0
        sta v_opos,x
        sta v_trans,x
        sta v_ins,x
        sta v_pwm,x
        lda #<endbyte
        sta v_patlo,x
        lda #>endbyte
        sta v_pathi,x
        lda #1
        sta v_dur,x
        sta v_on,x
        lda #4
        sta v_len,x
        lda #$ff
        sta v_wt,x
        jsr gateoff
        iny
        inx
        cpx #3
        bne @vl
        lda #1
        sta music_on
        rts

; portti kiinni äänelle X (ei ääneen 0 jos tehoste soi)
gateoff:
        txa
        bne @ok
        lda _slen
        bne @r
@ok:    lda vreg,x
        sta mreg
        tya
        pha
        ldy mreg
        lda v_ctrl,x
        and #$fe
        sta $d404,y
        pla
        tay
@r:     rts

; ---------------- music_play: kerran ruudussa IRQ:sta ----------------
_music_play:
        lda music_on
        beq @r
        dec mtick
        bpl @fx
        ldx _music_speed
        dex
        stx mtick
        ldx #2
@st:    jsr vstep
        dex
        bpl @st
@fx:    ldx #2
@fl:    jsr vfx
        dex
        bpl @fl
        ; kappale loppui (ääni 1 pysähtyi) -> ketjutus
        lda v_on+1
        bne @r
        lda chain
        cmp #$ff
        beq @r
        jmp mstart
@r:     rts

; ---------------- askel äänelle X ----------------
vstep:
        lda v_on,x
        beq @r
        dec v_dur,x
        beq fetch
@r:     rts

fetch:
        lda v_patlo,x
        sta mptr
        lda v_pathi,x
        sta mptr+1
        ldy #0
@rd:    lda (mptr),y
        iny
        cmp #$ff
        beq @endpat
        cmp #$c0
        bcs @ins
        cmp #$80
        bcs @dur
        cmp #$60
        bcc @note
        ; $60 tauko, $61 sidos
        sta mtmp
        jsr savep
        lda v_len,x
        sta v_dur,x
        lda mtmp
        cmp #$60
        bne @tie
        lda #$ff
        sta v_wt,x
        jmp gateoff
@tie:   rts
@ins:   and #$3f
        sta v_ins,x
        jmp @rd
@dur:   and #$3f
        sta v_len,x
        jmp @rd
@note:  clc
        adc v_trans,x
        sta v_note,x
        jsr savep
        lda v_len,x
        sta v_dur,x
        jmp noteon
@endpat:
        jsr nextpat
        bcc fetch
        rts                     ; ääni pysähtyi

; tallenna kuviopointteri (mptr + Y)
savep:
        tya
        clc
        adc mptr
        sta v_patlo,x
        lda mptr+1
        adc #0
        sta v_pathi,x
        rts

; seuraava kuvio järjestyslistasta; C=1 jos ääni pysähtyi
nextpat:
        lda v_ordlo,x
        sta mptr
        lda v_ordhi,x
        sta mptr+1
        ldy v_opos,x
@ol:    lda (mptr),y
        cmp #$ff
        beq @stop
        cmp #$fe
        beq @jump
        cmp #$c0
        bcc @pat
        sec
        sbc #$d0
        sta v_trans,x
        iny
        jmp @ol
@jump:  iny
        lda (mptr),y
        tay
        jmp @ol
@pat:   iny
        sty mtmp
        tay
        lda pat_lo,y
        sta v_patlo,x
        lda pat_hi,y
        sta v_pathi,x
        lda mtmp
        sta v_opos,x
        clc
        rts
@stop:  lda #0
        sta v_on,x
        lda #$ff
        sta v_wt,x
        jsr gateoff
        sec
        rts

; uusi nuotti: soitinparametrit + ADSR (taajuus ja aaltomuoto vfx:ssä samassa ruudussa)
noteon:
        ldy v_ins,x
        lda ins_wt,y
        sta v_wt,x
        lda ins_pw,y
        sta v_pw,x
        lda #0
        sta v_pwl,x
        lda ins_pwm,y
        sta v_pwm,x
        txa
        bne @ok
        lda _slen
        bne @r
@ok:    lda vreg,x
        sta mreg
        lda ins_ad,y
        pha
        lda ins_sr,y
        ldy mreg
        sta $d406,y
        pla
        sta $d405,y
        lda #0
        sta $d404,y
        sta $d402,y
        lda v_pw,x
        sta $d403,y
@r:     rts

; ---------------- ruutukohtaiset efektit äänelle X ----------------
vfx:
        lda v_on,x
        beq @r
        txa
        bne @ok
        lda _slen
        beq @ok
        lda #$ff                ; tehoste vei äänen: nuotti katkeaa
        sta v_wt,x
@r:     rts
@ok:    lda vreg,x
        sta mreg
        ldy v_wt,x
        cpy #$ff
        beq @pwm
@wl:    lda wt_ctrl,y
        cmp #$fe
        bcc @ent
        beq @hold
        lda wt_note,y           ; $ff: hyppy
        tay
        jmp @wl
@hold:  lda #$ff
        sta v_wt,x
        jmp @pwm
@ent:   sta v_ctrl,x
        lda wt_note,y
        iny
        sta mtmp
        tya
        sta v_wt,x
        lda mtmp
        bmi @abs
        clc
        adc v_note,x
        jmp @fq
@abs:   and #$7f
@fq:    cmp #95
        bcc @f2
        lda #94
@f2:    tay
        lda freq_hi,y
        sta mtmp
        lda freq_lo,y
        ldy mreg
        sta $d400,y
        lda mtmp
        sta $d401,y
        lda v_ctrl,x
        sta $d404,y
@pwm:   lda v_pwm,x
        beq @r2
        clc
        adc v_pwl,x
        sta v_pwl,x
        lda v_pw,x
        adc #0
        cmp #$0e
        bcc @p2
        lda #$02
@p2:    sta v_pw,x
        ldy mreg
        sta $d403,y
        lda v_pwl,x
        sta $d402,y
@r2:    rts
