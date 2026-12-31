; Tappojoulu – pieni SID-musiikkisoitin (raster-IRQ kutsuu music_play kerran ruudussa)
; Ääni 0 on yhteinen äänitehosteiden kanssa: kun _slen[0] != 0, soitin ei kirjoita ääneen 0.
;
; Nuotin elinkaari (GoatTrackerin käsikirjan resepti):
;   askel - 2 ruutua  seuraava nuotti luetaan, portti kiinni ja ADSR = $0F00 (hard restart):
;                     verhokäyrä ehtii nollaan, joten jokainen isku on samanlainen
;   askel             ADSR, pulssi ja aalto $09 (portti + testibitti): oskillaattori alkaa alusta
;   askel + 1 ->      aaltotaulukko, viivästetty vibrato, edestakainen pulssinleveys
; Suodin (alipäästö) on ääni 2:n basson: isku avaa sen ja se sulkeutuu eksponentiaalisesti
; kohti pohjaa, jota hidas aalto liikuttaa.
; Tempo on ruutua askelta kohti kuudestoistaosina ($48 = 4,5): murto-osa kertyy laskuriin mfrac,
; joten kiihdytys on tasainen. Pienin tempo on $30, koska ennakkoluku vaatii kolmen ruudun askeleen.
; Järjestyslistan komennot: $f0 n = tempo, $f1 n = suotimen pohja, $fe n = hyppy, $ff = loppu.
.export _music_start, _music_play, _music_speed, _music_song, _music_slow, _music_fast, _music_next, _music_queue
.import _slen
.import freq_lo, freq_hi, ins_ad, ins_sr, ins_pw, ins_pwm, ins_pwl, ins_pwh, ins_wt, ins_vib, ins_flt
.import wt_ctrl, wt_note
.import pat_lo, pat_hi, so_lo, so_hi, song_speed, song_next, song_groove, song_flt, song_res, song_mode, song_fast

mptr  = $fb
mtmp  = $fd
mreg  = $fe

N_NOTE = 1
N_REST = 2
N_TIE  = 3
N_STOP = 4

.segment "DATA"
_music_speed: .byte $40
_music_slow:  .byte 0          ; 1 = puolinopeus (bullet time)
_music_fast:  .byte 0          ; kuinka monta kertaa song_fast nopeutetaan: yöt neljännestä 1, päivät pelaajia - 1
_music_song:  .byte $ff
music_on:     .byte 0
mtick:        .byte 0
_music_next:  .byte $ff        ; kappale tämän jälkeen, $ff = ei mitään
_music_queue: .byte $ff        ; kappale, joka alkaa seuraavalta iskulta samassa tahdissa, $ff = ei mitään
endbyte:      .byte $ff
vreg:         .byte 0, 7, 14

.segment "BSS"
v_ordlo: .res 3
v_ordhi: .res 3
v_opos:  .res 3
v_patlo: .res 3
v_pathi: .res 3
v_dur:   .res 3                 ; askelia jäljellä
v_len:   .res 3                 ; viimeisin luettu kesto
v_cl:    .res 3                 ; soivan nuotin kesto
v_ins:   .res 3                 ; viimeisin luettu soitin
v_cins:  .res 3                 ; soiva soitin
v_new:   .res 3                 ; seuraava tapahtuma (N_*)
v_nn:    .res 3                 ; seuraava nuotti
v_note:  .res 3
v_trans: .res 3
v_wt:    .res 3
v_ctrl:  .res 3
v_fl:    .res 3
v_fh:    .res 3
v_pw:    .res 3
v_pwl:   .res 3
v_pwd:   .res 3                 ; pulssin suunta
v_vd:    .res 3                 ; vibraton viive
v_vp:    .res 3                 ; vibraton vaihe
v_dl:    .res 3                 ; vibraton askel (puolisävelaskel / 16)
v_dh:    .res 3
v_hr:    .res 3                 ; hard restart tehty
v_skip:  .res 3                 ; ensimmäinen ruutu soi testibitillä
v_on:    .res 3
groove:  .res 1
gpos:    .res 1
mstep:   .res 1                 ; askelia kappaleen alusta, iskulla jaollinen neljällä
mfrac:   .res 1
fcut:    .res 1
fbase:   .res 1
ffloor:  .res 1
flfo:    .res 1

; soitin ja data ajetaan KERNALin alta ($E800-, c64.cfg); ROM on poissa koko pelin ajan
.segment "HI"

; ---------------- void __fastcall__ music_start(u8 song) ----------------
.segment "CODE"
_music_start:
        php
        sei
        jsr mstart
        plp
        rts
.segment "HI"

mstart:
        sta _music_song
        ldy #$ff
        sty _music_queue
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
        jsr setspeed
        lda song_next,y
        sta _music_next
        lda song_groove,y
        sta groove
        lda song_flt,y
        sta fbase
        sta fcut
        lda #3
        sta gpos
        lda #2                  ; ensin luku (tahti 1), sitten ensimmäinen askel
        sta mtick
        lda #0
        sta flfo
        sta mstep
        sta mfrac
        sta $d415
        lda song_res,y          ; resonanssi ja suodatettavat äänet
        sta $d417
        lda song_mode,y         ; suotimen tyyppi ja voimakkuus
        sta $d418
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
        sta v_cins,x
        sta v_hr,x
        sta v_skip,x
        sta v_new,x
        sta v_pwd,x
        lda #<endbyte
        sta v_patlo,x
        lda #>endbyte
        sta v_pathi,x
        lda #1
        sta v_dur,x
        sta v_on,x
        lda #4
        sta v_len,x
        sta v_cl,x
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

; tempo A käyttöön; kappaleen oma määrä vähennetään music_fast kertaa. Säilyttää X:n ja Y:n.
setspeed:
        sta _music_speed
        lda _music_fast
        beq @r
        txa
        pha
        tya
        pha
        ldx _music_fast
        ldy _music_song
        lda _music_speed
@l:     sec
        sbc song_fast,y
        dex
        bne @l
        cmp #$30
        bcs @ok
        lda #$30
@ok:    sta _music_speed
        pla
        tay
        pla
        tax
@r:     rts

; portti kiinni äänelle X (ei ääneen 0 jos tehoste soi). Säilyttää Y:n.
gateoff:
        lda v_ctrl,x
        and #$fe
        sta v_ctrl,x
        txa
        bne @ok
        lda _slen
        bne @r
@ok:    tya
        pha
        ldy vreg,x
        lda v_ctrl,x
        sta $d404,y
        pla
        tay
@r:     rts

; ---------------- music_play: kerran ruudussa IRQ:sta ----------------
_music_play:
        lda music_on
        bne @go
        rts
@go:    dec mtick
        bmi @step
        lda mtick
        cmp #1
        bne @fx
        lda _music_queue        ; jonossa oleva kappale: ensimmäinen askel osuu iskulle, tempo jatkuu
        bmi @noq
        lda mstep
        and #3
        bne @noq
        lda _music_speed
        pha
        lda _music_next         ; jonottaja on jo valinnut jatkon
        pha
        lda _music_queue
        jsr mstart
        pla
        sta _music_next
        pla
        sta _music_speed
        lda #1                  ; ennakkoluku heti, askel kahden ruudun päästä kuten muutenkin
        sta mtick
@noq:   ldx #2
@pf:    jsr prefetch
        dex
        bpl @pf
        bmi @fx
        ; uusi askel. Groove: kaksi askelta pitkänä, kaksi lyhyenä = kolmimuunteinen kahdeksasosa
@step:  inc mstep
        ldx gpos
        inx
        txa
        and #3
        sta gpos
        lda _music_speed        ; murto-osa laskuriin, kokonaiset ruudut mtmp:hen
        asl
        asl
        asl
        asl
        clc
        adc mfrac
        sta mfrac
        lda _music_speed
        php
        lsr
        lsr
        lsr
        lsr
        plp
        adc #0
        sta mtmp
        lda gpos
        cmp #2
        lda mtmp
        bcs @short
        adc groove
        jmp @spd
@short: sbc groove
@spd:   ldx _music_slow
        beq @nos
        asl
@nos:   sec
        sbc #1
        sta mtick
        ldx #2
@st:    jsr vstep
        dex
        bpl @st
@fx:    ldx #2
@fl:    jsr vfx
        dex
        bpl @fl
        jsr filter
        ; kappale loppui (ääni 1 pysähtyi) -> ketjutus
        lda v_on+1
        bne @r
        lda _music_next
        cmp #$ff
        beq @r
        jmp mstart
@r:     rts

; ---------------- suodin ----------------
filter:
        inc flfo
        lda flfo                ; hidas kolmioaalto 0..31, jakso n. 5 s
        bpl @u
        eor #$ff
@u:     lsr
        lsr
        clc
        adc fbase
        sta ffloor
        lda fcut
        sec
        sbc ffloor
        bcc @set                ; pohja nousi ohi
        lsr
        lsr
        lsr
        sta mtmp
        beq @set
        lda fcut
        sec
        sbc mtmp
        jmp @w
@set:   lda ffloor
@w:     sta fcut
        sta $d416
        rts

; ---------------- ennakkoluku äänelle X: mitä seuraavalla askeleella tapahtuu ----------------
prefetch:
        lda v_on,x
        beq @r
        lda v_dur,x
        cmp #1
        bne @r
        jsr fetch
        lda v_new,x
        cmp #N_NOTE
        bne @r
        lda v_cl,x              ; yhden askeleen nuotit ovat liian lyhyitä: vanha tapa
        cmp #2
        bcc @r
        lda #1
        sta v_hr,x
        lda #$ff
        sta v_wt,x
        jsr gateoff
        txa
        bne @ok
        lda _slen
        bne @r
@ok:    ldy vreg,x
        lda #$0f
        sta $d405,y
        lda #0
        sta $d406,y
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
        beq @rest
        lda #N_TIE
        bne @ev
@rest:  lda #N_REST
        bne @ev
@ins:   and #$3f
        sta v_ins,x
        bpl @rd
@dur:   and #$3f
        sta v_len,x
        bpl @rd
@note:  clc
        adc v_trans,x
        sta v_nn,x
        lda #N_NOTE
@ev:    sta v_new,x
        ; tallenna kuviopointteri (mptr + Y)
        tya
        clc
        adc mptr
        sta v_patlo,x
        lda mptr+1
        adc #0
        sta v_pathi,x
        rts
@endpat:
        jsr nextpat
        bcc fetch
        lda #N_STOP
        sta v_new,x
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
        cmp #$f0
        bcs @cmd
        sec
        sbc #$e0
        sta v_trans,x
        iny
        jmp @ol
@jump:  iny
        lda (mptr),y
        tay
        jmp @ol
@cmd:   lsr                     ; C: 0 = tempo, 1 = suotimen pohja
        iny
        lda (mptr),y
        iny
        bcs @flt
        jsr setspeed
        jmp @ol
@flt:   sta fbase
        jmp @ol
@pat:   iny
        pha
        tya
        sta v_opos,x
        pla
        tay
        lda pat_lo,y
        sta v_patlo,x
        lda pat_hi,y
        sta v_pathi,x
        clc
        rts
@stop:  sec
        rts

; ---------------- askel äänelle X ----------------
vstep:
        lda v_on,x
        beq @r
        dec v_dur,x
        bne @r
        lda v_len,x
        sta v_dur,x
        sta v_cl,x
        lda v_new,x
        cmp #N_NOTE
        beq noteon
        cmp #N_TIE
        beq @r
        cmp #N_REST
        beq @off
        lda #0
        sta v_on,x
@off:   lda #$ff
        sta v_wt,x
        jmp gateoff
@r:     rts

; uusi nuotti: soitinparametrit + ADSR
noteon:
        lda v_nn,x
        sta v_note,x
        ldy v_ins,x
        tya
        sta v_cins,x
        lda ins_wt,y
        sta v_wt,x
        lda ins_pw,y
        bmi @keep               ; $ff: pulssi jatkaa siitä mihin jäi
        sta v_pw,x
        lda #0
        sta v_pwl,x
        sta v_pwd,x
@keep:  lda ins_flt,y
        beq @nof
        sta fcut
@nof:   lda ins_vib,y
        sta v_vd,x
        lda #0
        sta v_vp,x
        txa
        bne @ok
        lda _slen
        bne @r
@ok:    lda ins_ad,y
        pha
        lda ins_sr,y
        ldy vreg,x
        sta $d406,y
        pla
        sta $d405,y
        lda v_pwl,x
        sta $d402,y
        lda v_pw,x
        sta $d403,y
        lda v_hr,x
        beq @soft
        lda #0
        sta v_hr,x
        lda #1
        sta v_skip,x
        lda #$09
        sta $d404,y
        rts
@soft:  sta $d404,y
@r:     lda #0
        sta v_hr,x
        rts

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
        lda #0
        sta v_skip,x
        sta v_vd,x
@r:     rts
@ok:    lda v_skip,x
        beq @go
        dec v_skip,x
        rts
@go:    lda vreg,x
        sta mreg
        ldy v_wt,x
        cpy #$ff
        bne @wl
        jmp vibrato
@wl:    lda wt_ctrl,y
        cmp #$fd
        beq slide
        cmp #$fe
        bcc @ent
        beq @hold
        lda wt_note,y           ; $ff: hyppy
        tay
        jmp @wl
@hold:  lda #$ff
        sta v_wt,x
        jmp vibinit
@ent:   sta v_ctrl,x
        lda wt_note,y
        sta mtmp
        iny
        tya
        sta v_wt,x
        lda mtmp
        bmi @abs
        cmp #$40                ; $40-$7f: alaspäin
        bcc @up
        ora #$80
@up:    clc
        adc v_note,x
        jmp @fq
@abs:   and #$7f
@fq:    cmp #95
        bcc @f2
        lda #94
@f2:    tay
        lda freq_hi,y
        sta v_fh,x
        lda freq_lo,y
        sta v_fl,x
        ldy mreg
        sta $d400,y
        lda v_fh,x
        sta $d401,y
        lda v_ctrl,x
        sta $d404,y
        jmp pulse

; liuku: taajuus muuttuu 8 * wt_note (etumerkillinen) joka ruudussa, kunnes nuotti loppuu
slide:
        lda wt_note,y
        sta mtmp
        ldy #0
        asl
        bcc @p
        dey
@p:     sty mptr
        ldy #3
@s:     asl mtmp
        rol mptr
        dey
        bne @s
        clc
        lda v_fl,x
        adc mtmp
        tay
        lda v_fh,x
        adc mptr
        sta mptr+1
        ror                     ; muistinumero bittiin 7
        eor mptr                ; ylivuoto, jos se on eri kuin suunnan etumerkki
        bpl @go
        jmp pulse               ; reunalla: pysy viimeisessä taajuudessa
@go:    tya
        sta v_fl,x
        ldy mreg
        sta $d400,y
        lda mptr+1
        sta v_fh,x
        sta $d401,y
        jmp pulse

; vibraton askel sävelen mukaan: (f[n+1] - f[n]) / 16
vibinit:
        lda v_vd,x
        beq pulse
        ldy v_note,x
        sec
        lda freq_lo+1,y
        sbc freq_lo,y
        sta v_dl,x
        lda freq_hi+1,y
        sbc freq_hi,y
        ldy #4
@s:     lsr
        ror v_dl,x
        dey
        bne @s
        sta v_dh,x
        jmp pulse
vibrato:
        lda v_vd,x
        beq pulse
        cmp #1
        beq @on
        dec v_vd,x
        bne pulse
@on:    ldy v_vp,x              ; kolmioaalto: 3 ylös, 6 alas, 3 ylös
        iny
        cpy #12
        bcc @p
        ldy #0
@p:     tya
        sta v_vp,x
        cpy #3
        bcc @add
        cpy #9
        bcs @add2
        sec
        lda v_fl,x
        sbc v_dl,x
        sta v_fl,x
        lda v_fh,x
        sbc v_dh,x
        jmp @w
@add2:  clc
@add:   lda v_fl,x
        adc v_dl,x
        sta v_fl,x
        lda v_fh,x
        adc v_dh,x
@w:     sta v_fh,x
        ldy mreg
        sta $d401,y
        lda v_fl,x
        sta $d400,y

; pulssinleveys kulkee edestakaisin soittimen rajojen välissä
; (joka toinen ruutu tuplavauhdilla: puolet halvempi, kuulostaa samalta)
pulse:
        lda flfo
        lsr
        bcs @r
        ldy v_cins,x
        lda ins_pwm,y
        beq @r
        asl
        sta mtmp
        lda v_pwd,x
        bne @down
        clc
        lda v_pwl,x
        adc mtmp
        sta v_pwl,x
        lda v_pw,x
        adc #0
        sta v_pw,x
        cmp ins_pwh,y
        bcc @w
        lda #1
        sta v_pwd,x
        bne @w
@down:  sec
        lda v_pwl,x
        sbc mtmp
        sta v_pwl,x
        lda v_pw,x
        sbc #0
        sta v_pw,x
        cmp ins_pwl,y
        bcs @w
        lda ins_pwl,y           ; ei alle rajan: ennen pohjaa käännytään
        sta v_pw,x
        lda #0
        sta v_pwl,x
        sta v_pwd,x
@w:     ldy mreg
        lda v_pwl,x
        sta $d402,y
        lda v_pw,x
        sta $d403,y
@r:     rts
