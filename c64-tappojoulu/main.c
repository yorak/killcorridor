/* TAPPOJOULU – Commodore 64 (cc65). Vain ohjaimet: portti 2 = pelaaja 1, portti 1 = pelaaja 2.
   Moottori tuntee neljä pelaajaa; 3 ja 4 liikkuvat toistaiseksi vain testiohjauksella (dbg_joy) */
#include <cbm.h>
#include <string.h>

#pragma static-locals(on)

typedef unsigned char u8;
typedef signed char s8;
typedef unsigned int u16;
typedef signed int s16;

#define PEEK(a) (*(volatile u8*)(a))
#define POKE(a, v) (*(volatile u8*)(a) = (v))
#define SCR ((u8*)0xC000)
#define CHR ((u8*)0xC800)
#define SPRM ((u8*)0xE000)
#define COLR ((u8*)0xD800)
#define FS ((u8*)0xC050)
#define FC ((u8*)0xD850)
#define SPTR ((u8*)0xC3F8)
#define SPX(n) (*(volatile u8*)(0xD000 + (n) * 2))
#define SPY(n) (*(volatile u8*)(0xD001 + (n) * 2))
#define SPCOL(n) (*(volatile u8*)(0xD027 + (n)))
#define SIDR(v, r) (*(volatile u8*)(0xD400 + (v) * 7 + (r)))

#define NC 920

#define T_GRASS 0
#define T_PIT 1
/* -DRALLY: ohjeet rallienglanniksi (suomen lauserakenne, ei artikkeleita, ei ajovitsejä), pyssyt ja huudot pysyvät suomeksi */
#ifdef RALLY
#define TR(fi, en) en
#else
#define TR(fi, en) fi
#endif
#define T_SPIKE 2
#define T_WATER 3
#define T_SPAWN 4
#define T_RUBBLE 5
#define T_ROCK 16
#define T_TREE 17
#define T_BLOCK 18
#define T_LIT 19
#define T_BEDROCK 20

#define FL_BLOOD 1
#define FL_GIFT 2
#define FL_MED 4
#define FL_PATH 8
#define FL_PBOX 64
#define FL_GUN 128 /* pyssyn tyyppi on ruudun hp:ssä */
#define FL_THING (FL_MED | FL_GIFT | FL_GUN)
#define FL_POOL 16 /* FL_BLOODin lisäksi: roiske on kasvanut lammikoksi */
#define FL_DRENCH 32 /* ja lammikko täysin punaiseksi */
#define FL_KEEP (FL_BLOOD | FL_POOL | FL_DRENCH | FL_PBOX | FL_PATH)

/* sivurajoille kohdistetut taulukot vapaassa muistissa (ohjelma < $9800, pino $B800-$BFFF) */
#define map ((u8 *)0x9800)
#define hp ((u8 *)0x9C00)
#define fl ((u8 *)0xA000)
#define occ ((u8 *)0xA400)
#define tv ((u8 *)0xA800)
/* aamun reittikenttä: etäisyys keskelle, laskettu kerran päivässä. Sama osoite sys.s:ssä (ROUTEA) */
#define route ((u8 *)0xC400)

extern volatile u8 frame_flag;
extern u8 *flow_cur;
extern u8 flow_busy;
extern u16 flow_pops;
extern u8 flow_ovf;
extern u8 flow_n, flow_sl[4], flow_sh[4]; /* polkuhaun lähtösolut */
void __fastcall__ swap_pl(u8 k);
/* pelaajien ruudut hirviöille: päivittyvät pelaajan vuorolla. pal = 1, jos pelaaja on kentällä */
extern u8 pcx[4], pcy[4], pal[4], cl_d;
u8 __fastcall__ closest(u8 cx, u8 cy); /* lähin pelaaja, etäisyys cl_d:hen (255 = ei ketään) */
#ifdef BOT /* bottikäännös on ilman musiikkia: tilaa botille */
u8 music_slow, music_fast, music_next, music_queue;
#define music_start(s) ((void)0)
#else
void __fastcall__ music_start(u8 song);
extern u8 music_slow, music_fast, music_next, music_queue; /* bullet time, nopeat yöt, seuraava kappale, iskua odottava kappale */
#endif
void __fastcall__ snow_step(u8 wind);
#define M_TITLE 0
#define M_DAY 1
#define M_NIGHT 2
#define M_DAWN 3
#define M_DEATH 4
#define M_TREE 5
#define M_SLEEVES 6
#define M_GOD 7
#define M_TROLL 8
/* kappaleet kiertävät kolmen vuorokauden jaksoissa; neljännestä yöstä alkaen yöt soivat nopeampina */
static const u8 DSONG[3] = {M_DAY, M_TREE, M_SLEEVES}, NSONG[3] = {M_NIGHT, M_GOD, M_TROLL};
u16 dbg_pops, dbg_ovfc, dbg_flown;
extern u8 fieldbg, hudbg, fscroll, bordcol;
extern u16 seed;
void irq_init(void);
void flow_reset(void);
void flow_start(void);
u8 __fastcall__ flow_run(u8 budget);
u8 rnd(void);
extern const u8 gfx_chars[];
extern const u8 gfx_sprites[];
extern const u8 bedch[];
extern const u8 gfx_nsprites;

/* testiohjaus monitorista: dbg_mode=1 -> ohjaimet = dbg_joy[0..3], 2 -> botti (vain BOT) */
u8 dbg_mode, dbg_joy[4], dbg_cmd;
u16 dbg_seed, dbg_frames, dbg_over, dbg_maxl, dbg_l0, dbg_steps, dbg_flowf, dbg_flow0;

u16 ROW[25];
static const s16 NOFF[4] = {-40, 40, -1, 1};
static const s8 DX[8] = {1, 1, 0, -1, -1, -1, 0, 1};
static const s8 DY[8] = {0, 1, 1, 1, 0, -1, -1, -1};
static const s16 DOFF[8] = {1, 41, 40, 39, -1, -41, -40, -39};
static const u8 JDIR[16] = {255, 6, 2, 255, 4, 5, 3, 255, 0, 7, 1, 255, 255, 255, 255, 255};
static const u8 BIT[8] = {1, 2, 4, 8, 16, 32, 64, 128};

/* ---------------- tila ---------------- */
/* nollasivulla, varaus fast.s:ssä: KERNAL ja BASIC eivät ole käytössä */
extern u8 phase; /* 0 otsikko 1 päivä 2 yö 3 kuollut 4 odottaa uutta peliä */
extern u16 frame;
extern u16 dc, tac;
extern u8 d_ch, d_cl, tach, tacl;
#pragma zpsym("phase")
#pragma zpsym("frame")
#pragma zpsym("dc")
#pragma zpsym("tac")
#pragma zpsym("d_ch")
#pragma zpsym("d_cl")
#pragma zpsym("tach")
#pragma zpsym("tacl")
u8 night, nightsurv;
u16 kills, hiscore;
u8 kdig[5];
u16 day_t;
u8 to_spawn, spawn_t, spawn_int, nspw;
u8 team; /* pelaajia yön alussa - 1 */
/* vaikeus yön n mukaan, 1-4 pelaajaa erikseen (test/bal.py voi vaihtaa ajon aikana).
   Vain määrä, tahti ja lajit muuttuvat: sama hirviö on joka yö yhtä kestävä, nopea ja vahva */
#define D_N0 0     /* hirviöitä N0 + n * NK */
#define D_NK 1
#define D_I0 2     /* syntyväli ruutuina I0 - n * IK, vähintään IMIN */
#define D_IK 3
#define D_IMIN 4
#define D_T 5      /* pahempia lajeja näin monen yön verran lisää joka yö yöstä 3 alkaen */
#define D_PAIR 6   /* tästä yöstä alkaen syntyy myös pareja */
#define D_G0 7     /* Suurkrampuksen ensimmäinen yö */
#define D_GK 8     /* Suurkrampuksia 1 + (n - G0) * GK / 2 */
u8 dif[4][9] = {{8, 10, 40, 6, 6, 1, 3, 5, 4}, {4, 24, 28, 6, 4, 2, 2, 4, 5},
                {2, 32, 26, 7, 2, 3, 2, 4, 7}, {4, 36, 24, 7, 2, 4, 2, 4, 14}};
u8 spike_cap = 3; /* näin monta ruumista täyttää piikkikuopan, sitten siitä kävellään yli */
u8 spike_dmg = 5; /* kaataa krampuksen ja tontun yhdellä askeleella */
u8 gi_n, gi_t, gi_step; /* Suurkrampuksia tulossa, syntymää seuraavaan, väli */
u16 SPC[4];
u8 spord[4];

/* Pelaajan tila. pl on käsiteltävä pelaaja, pn muut kolme; SWAP(k) vaihtaa pl:n ja pelaajan k + 1, joten kaikki
   pelaajakoodi lukee suoria osoitteita. Vuorojen ulkopuolella pl = pelaaja 1 ja pn[k - 1] = pelaaja k + 1. */
typedef struct {
    u16 px, py, pc;
    u16 pbox[4];
    u8 sig[4]; /* rungon ruudut: sarakkeet ja rivit */
    u8 pdir, panim, pinv, php;
    u8 heat, overheat, fire_cd, act_cd;
    u8 item, placing;
    u8 joy, ojoy, on;
    u8 gun;
    u8 edge; /* tuli painettiin ruudussa, jossa pelaajalla ei ollut vuoroa */
} Player;
extern Player pl;
extern u8 pi; /* käsiteltävän pelaajan numero 0-3 */
#pragma zpsym("pl")
#pragma zpsym("pi")
Player pn[3];
static Player *const PP[4] = {&pl, &pn[0], &pn[1], &pn[2]};
typedef char player_size_ok[1 / (sizeof(Player) == 33)]; /* PLSIZE sys.s:ssä ja test/vh.py:ssä */
#define OFF 0
#define ALIVE 1
#define FALLEN 2
#define SWAP(k) do { swap_pl(k); pi ^= (k); } while (0)
u8 nalive; /* pelaajia kentällä */
/* 1 = pelaajia on 3-4: parit (1, 2) ja (3, 4) pelaavat vuororuuduin, kaksi ruutua kerralla. Liike lasketaan
   kummankin ruudun ohjaimesta (ojoy, joy), ja ajastimet kulkevat kaksi askelta, joten vauhti ja tulinopeus ovat samat */
u8 quad;
/* hirviöitä kentällä enintään, kun pelaajia on 1-4: pelaajat vievät ruutuaikaa */
u8 zmax[4] = {36, 28, 32, 36}; /* kolme ja neljä ampuu 28 liian helposti */
/* spritet: 0-3 pelaajat, 4-6 sisälmykset (yöllä 6 myös lentävä seinä), 7 räjähdys ja lentävä lahja.
   Reki: 4-5 porot, 6 pukki, 7 lava ilmassa. Kun pelaajia 3-4 ei ole kentällä, 2-3 näyttävät pelaajien 1-2
   kohderuudut; muuten kohderuutu on vilkkuva merkki. */
u8 pmc; /* pelaajien 3-4 spritebitit, kun he ovat kentällä */
u16 curc[4]; /* ruutu, jossa pelaajan kohdemerkki on, 0 = ei missään */
#define MCOL 0x73 /* moniväriset spritet: pelaajat 1-2 ja sisälmykset; pelaajat 3-4 pmc:stä */
#define CURCH 38 /* kohdemerkit 39-42, tavara 1-4 (35-37 ovat veriroiskeita) */
u8 pmoving, pdead_t;
#ifdef BOT
u16 dbg_dmg[5];
u8 bot_got[4][5], bot_put[4][5]; /* noudot ja käytöt tavaroittain */
#endif

/* tavarat (reen lasti ja pelaajan käsissä) */
#define I_NONE 0
#define I_SHOVEL 1
#define I_SPIKE 2
#define I_BLOCK 3
#define I_LIGHT 4

/* pyssyt: kullakin pelaajalla yksi. Uudet tulevat lahjoista. */
#define NGUN 4
#define G_PISTOL 0
#define G_SHOT 1
#define G_AUTO 2
#define G_ROCKET 3
/* kantama, vahinko ja läpäisy ovat fast.s:ssä */
static const u8 GCD[NGUN] = {7, 12, 4, 50};
static const u8 GHEAT[NGUN] = {14, 21, 9, 100};
static const char *const GUNN[NGUN] = {"pyssy     ", "haulikko  ", "sarjatuli ", "singko    "};

/* reki */
#define SL_OFF 0
#define SL_IN 1
#define SL_PARK 2
#define SL_OUT 3
#define SL_LANDX 128
#define SL_LANDY 145
#define SL_FLY 60
#define SL_THROW 80 /* näin kauan ennen päivän viimeistä lähtöä pukki alkaa heittää lahjoja: neljä lentoa ehtii */
/* lapio, piikit, puuseinät, valot: reen odotusaika ja hetki (päivän alusta), jolloin se lähtee tulemaan */
/* rivi = pelaajia päivän alussa - 1. Mitä useampi rakentaa, sitä lyhyempi päivä, mutta ensimmäiseen rekeen jää
   enemmän aikaa sopia suunnitelmasta. Päivät lyhenevät tasavälein (360 ruutua), koska musiikki nopeutuu askelittain */
u16 SLPARK[4][5] = {{0, 280, 650, 900, 600}, {0, 340, 600, 680, 420}, {0, 280, 500, 560, 340}, {0, 240, 390, 410, 255}};
u16 SLCALL[4][5] = {{0, 180, 580, 1380, 2430}, {0, 180, 660, 1440, 2250}, {0, 210, 620, 1280, 1970}, {0, 240, 620, 1150, 1695}};
u16 DAY_T[4] = {3590, 3230, 2870, 2510}; /* viimeinen reki lähtee 500 ruutua ennen iltaa: 10 s aikaa avata lahjat ja valita pyssy */
u8 crew; /* rivi, jolla tämä päivä alkoi */
u8 SLRESP[4][5] = {{0, 45, 45, 110, 45}, {0, 22, 35, 85, 30}, {0, 15, 42, 72, 30}, {0, 11, 40, 55, 30}}; /* noudetun tilalle uusi, tavaroittain */
#define SL_RESP SLRESP[crew][sl_item]
u8 sl_st, sl_item, sl_y, sl_b, sl_rt; /* sl_b: paikat lavalla, 1 = vasen, 2 = oikea */
u8 ngift, pr_n, pr_t, pr_y; /* avaamattomat lahjat kentällä; lähtiessä heitettävät, lento, korkeus */
u16 pr_c, pr_x;
#define MAXGIFT 4
u8 sl_tile; /* 1 = lava piirretty merkkeinä: spritet riittävät kahteen poroon */
#define BEDX 22     /* lavan ruudut: sarakkeet 22-24, rivit 9-11. Niihin ei voi rakentaa */
#define BEDC (9 * 40 + BEDX)
#define BEDCH 224   /* merkit 224-232, yhteiset ketjutekstin loppupään kanssa (se näkyy vain yöllä) */
static u8 in_bed(u16 c) {
    c -= BEDC;
    return c < 3 || (c >= 40 && c < 43) || (c >= 80 && c < 83);
}
u8 sl_last, sl_age; /* viimeksi noutanut väistää hetken uutta tavaraa: pelaaja 1 ei vie kaikkea vuoroetunsa takia */
u16 sl_x, sl_t;

/* valokuuset */
#define NLIT 12
/* $BA00-$BDFF on vapaata C-pinon ($C000:sta alas) ja $B800:n (botin jono) välissä */
#define litc ((u16 *)0xBDA0)
#define litt ((u8 *)0xBDB8)
/* litt: 0 vapaa, 255 virittämättä, muuten sytytysaika */
u8 nlit; /* 0 = ei yhtään, ohita tarkistus */

u8 flow_dirty, route_dirty, flow_isroute;
u8 shake, flash_t, msg_t;
u8 hud_dirty, hudp[4]; /* yhteiset ja pelaajakohtaiset osat, jotka pitää piirtää */
u8 hquad; /* 1 = neljän pelaajan tilarivi: pelaaja 3 tai 4 on tullut mukaan */
u8 grasscol;
u8 basebg;
u8 msbx;
u8 fade_t, fade_dir;
u8 tcell_ok;
u16 tcell;
u8 waterA[8], litA[8];

/* zombit */
#define MAXZ 36
u8 ztm[MAXZ];
u16 zc[MAXZ];
#define BZ(n) ((u8 *)0xBC80 + (n) * MAXZ)
#define zt BZ(0)
#define zh BZ(1)
#define zch BZ(2)
#define zfr BZ(3)
#define zfc BZ(4)
#define zx BZ(5)
#define zy BZ(6)
#define zr BZ(7)
/* zr: 1 = kulkee aamulla piirrettyä reittiä, 0 = jahtaa tonttuja */
u8 nz;
u8 zlist[MAXZ];
extern u8 zready[MAXZ], nready, zs_k, zs_cd, zs_r;
extern u16 zs_c, zs_bn;
#pragma zpsym("zs_k")
#pragma zpsym("zs_cd")
#pragma zpsym("zs_r")
#pragma zpsym("zs_c")
#pragma zpsym("zs_bn")
u8 zdec(void);
u8 zscan(void);
static const u8 ZSTEP[5] = {15, 8, 19, 21, 24};
/* 0 krampus, 1 tonttu, 2 peikko, 3 lumiukko, 4 Suurkrampus: 2x2 ruutua, zc = vasen yläruutu, zfc = seiniä heitettävänä */
#define T_GIANT 4
static const u8 QOFF[4] = {0, 1, 40, 41};
u8 rk_on; /* seinä lentää (pr_c, pr_t, pr_x, pr_y); arvo on sen sprite */
static const u8 ZHP[5] = {5, 3, 14, 6, 30};
static const u8 ZSTAG[5] = {6, 4, 3, 7, 4};
static const u8 ZDMG[5] = {10, 8, 17, 10, 20};
static const u8 ZWALL[5] = {8, 6, 24, 8, 0};

/* $BC00-$BC7F: väliaikaiset merkit (jäljet, välähdykset), fast.s */

/* sisälmykset: spritet 4-6 */
#define NG 3
extern u8 gxl[NG], gxh[NG], gyl[NG], gyh[NG], gzl[NG], gzh[NG];
extern u8 gvxl[NG], gvxh[NG], gvyl[NG], gvyh[NG], gvzl[NG], gvzh[NG], glife[NG];
u8 gib_phys(void);
u8 gnext;

/* räjähdys (sprite 7) */
u8 ex_t;
#define NEXQ 12
#define exq_c ((u16 *)0xBDC4)
#define exq_t ((u8 *)0xBDDC)
#define exq_r ((u8 *)0xBDE8)
#define exq_o ((u8 *)0xBDF4)
u8 nexq; /* o = tekijä, r=1 lumiukko, r=3 valokuusi */

/* ketjutapot: lyhyin välein tulevat tapot kasvattavat ketjua, kynnykset käynnistävät hidastuksen */
#define COMBO_GAP 25
u8 shooter;          /* kenen teko on käsittelyssä: 0 ei kenenkään, muuten pelaajan bitti */
u8 combo_n, combo_t, combo_who;
u8 bt_rest;          /* tauko (maailman ruutuja), ennen kuin hidastus voi taas alkaa */
u8 bt;               /* hidastusta jäljellä (ruutuja) */
u8 dbg_bt[5];        /* testeille: kynnysten ylitykset, [4] = jouluduot */
/* ponnahdusteksti: kaksinkertaiset kirjaimet merkeistä 160-, kirjain ruudussa */
const char *pop_s, *pop_next;
u8 pop_len, pop_i, pop_t;
u16 pop_c;

/* ääni */
u8 sf[3], slen[3], sw[3], spri[3];
s8 sd[3];

/* ---------------- apurutiinit ---------------- */
static const u8 VB[3] = {0, 7, 14};
#ifdef BOT /* äänetön testikäännös: tila botille */
#define sfx(v, wave, ad, f, d, len, pri)
#define sfx_update()
#else
static void sfx(u8 v, u8 wave, u8 ad, u8 f, s8 d, u8 len, u8 pri) {
    static u8 *p;
    v = 0; /* musiikki käyttää ääniä 1-2 (ja 0:aa kun tehoste ei soi) */
    if (slen[v] && spri[v] > pri) return;
    slen[v] = len;
    p = (u8 *)0xD400 + VB[v];
    p[4] = 0;
    p[5] = ad;
    p[6] = 0;
    p[0] = 0;
    p[1] = f;
    p[2] = 0;
    p[3] = 8;
    p[4] = wave | 1;
    sf[v] = f; sd[v] = d; slen[v] = len; sw[v] = wave; spri[v] = pri;
}
static void sfx_update(void) {
    if (!slen[0]) return;
    if (slen[0] == 1) SIDR(0, 4) = sw[0];
    else { sf[0] += sd[0]; SIDR(0, 1) = sf[0]; }
    --slen[0];
}
#endif
#define S_SHOT() sfx(0, 0x80, 0x06, 0x38, -6, 4, 1)
#define S_HIT() sfx(1, 0x80, 0x05, 0x0c, 0, 3, 1)
#define S_SPLAT() sfx(1, 0x80, 0x08, 0x09, -1, 8, 3)
#define S_BOOM() sfx(1, 0x80, 0x0b, 0x05, 0, 30, 9)
#define S_DIG() sfx(2, 0x80, 0x04, 0x1c, -2, 3, 2)
#define S_BUILD() sfx(2, 0x40, 0x05, 0x08, 2, 5, 2)
#define S_PICK() sfx(2, 0x10, 0x07, 0x20, 6, 9, 5)
#define S_HURT() sfx(2, 0x20, 0x07, 0x12, -2, 8, 6)
#define S_DENY() sfx(2, 0x40, 0x03, 0x04, 0, 4, 1)
#define S_HOT() sfx(2, 0x80, 0x08, 0x40, -3, 15, 4)
#define S_THUD() sfx(2, 0x80, 0x03, 0x04, 0, 2, 0)
#define S_NIGHT() sfx(2, 0x20, 0x0c, 0x05, 0, 60, 8)
#define S_DAWN() sfx(2, 0x10, 0x0a, 0x18, 1, 40, 8)
#define S_BELL() sfx(2, 0x10, 0x09, 0x40, -1, 14, 7)

static void spos(u8 n, u16 x, u8 y) {
    SPX(n) = (u8)x;
    SPY(n) = y;
    if (x & 256) msbx |= BIT[n]; else msbx &= ~BIT[n];
}
static void spr_on(u8 n) { POKE(0xD015, PEEK(0xD015) | BIT[n]); }
static void spr_off(u8 n) { POKE(0xD015, PEEK(0xD015) & ~BIT[n]); }

static void puts_at(u8 x, u8 y, const char *s, u8 col) {
    static u8 *p, *q, ch;
    p = SCR + ROW[y] + x;
    q = COLR + ROW[y] + x;
    while ((ch = *s++)) {
        if (ch >= 0x40 && ch < 0x60) ch -= 0x40;
        *p++ = ch;
        *q++ = col;
    }
}
static void clr_row(u8 y, u8 col) {
    memset(SCR + ROW[y], 32, 40);
    memset(COLR + ROW[y], col, 40);
}
static void pnum(u8 x, u8 y, u16 v, u8 digits, u8 col) {
    static u8 *p, *q;
    p = SCR + ROW[y] + x + digits;
    q = COLR + ROW[y] + x;
    memset(q, col, digits);
    while (digits--) {
        *--p = '0' + (u8)(v % 10);
        v /= 10;
    }
}
static void bar(u8 x, u8 y, u8 val, u8 len, u8 col) {
    /* val 0..len*4 */
    static u8 *p, *q, i;
    p = SCR + ROW[y] + x;
    q = COLR + ROW[y] + x;
    for (i = 0; i < len; ++i) {
        if (val >= 4) { p[i] = 100; val -= 4; }
        else if (val == 0) p[i] = 32;
        else { p[i] = 104 - val; val = 0; }
        q[i] = col;
    }
}

/* ---------------- piirto ---------------- */
/* fast.s: ruutu dc (tai c) näytölle; merkki ja väri kulkevat d_ch:n ja d_cl:n kautta */
void drawc(void);
void __fastcall__ draw(u16 c);
/* maassa seisovan reen lava peittää ruutunsa; fast.s kutsuu, kun sl_tile = 1 */
void bed_over(void) {
    static u8 o;
    if (!in_bed(dc)) return;
    o = (u8)(dc - BEDC);
    d_ch = BEDCH + o;
    d_cl = 8 + 7;
    if (o >= 80) { d_ch -= 74; d_cl = 8 + 1; }
    else if (o >= 40) d_ch -= 37;
}
static void draw_all(void) {
    for (dc = 0; dc < NC; ++dc) drawc();
}

/* väliaikaiset merkit näkyvät kaksi ruutua (fast.s) */
void tmp_put(void);
void tmp_update(void);
void tmp_clear(void);
#define tmp_add(c, ch, col) (tac = (c), tach = (ch), tacl = (col), tmp_put())
/* joka osuma samaan ruutuun: roiske -> lammikko -> täysin punainen */
static void bleed(u16 c) {
    static u8 f;
    f = fl[c];
    fl[c] = f | (!(f & FL_BLOOD) ? FL_BLOOD : !(f & FL_POOL) ? FL_POOL : FL_DRENCH);
}
static void blood(u16 c) {
    if (map[c] != T_WATER && map[c] != T_BEDROCK && map[c] != T_SPAWN) {
        bleed(c);
        if (!occ[c]) draw(c);
    }
}

/* ---------------- sisälmykset ---------------- */
static void gib(u16 x, u16 y, u8 col, u8 kind) {
    static u8 i;
    static u16 v;
    if (sl_st) return; /* reki käyttää samoja spritejä */
    i = gnext;
    if (++gnext == NG) gnext = 0;
    if (i == 2 && rk_on) i = 0; /* seinä lentää tällä spritellä */
    gxh[i] = (u8)(x >> 1);
    gxl[i] = 0;
    gyh[i] = (u8)y;
    gyl[i] = 0;
    gzh[i] = 4;
    gzl[i] = 0;
    v = ((u16)(rnd() & 127) << 1) - 128;
    gvxl[i] = (u8)v; gvxh[i] = (u8)(v >> 8);
    v = ((u16)(rnd() & 127) << 1) - 128;
    gvyl[i] = (u8)v; gvyh[i] = (u8)(v >> 8);
    v = 350 + (rnd() & 255);
    gvzl[i] = (u8)v; gvzh[i] = (u8)(v >> 8);
    glife[i] = 50 + (rnd() & 15);
    SPTR[4 + i] = kind;
    SPCOL(4 + i) = col;
    spr_on(4 + i);
}
static void gib_update(void) {
    static u8 r, i, xh, yh;
    r = gib_phys();
    if (!r) return;
    for (i = 0; i < NG; ++i) {
        if (r & BIT[i]) {
            xh = gxh[i] >> 2;
            yh = gyh[i] >> 3;
            if (xh > 0 && xh < 39 && yh > 0 && yh < 22) blood(ROW[yh] + xh);
        }
    }
}

/* ---------------- HUD ---------------- */
#define H_HP 1
#define H_HEAT 2
#define H_ITEM 4
#define H_PHASE 64
#define H_KILLS 128
static const char *const ITEMN[5] = {"", TR("lapio     ", "shovel    "), TR("piikit    ", "spikes    "), TR("puusein[  ", "wood wall "), TR("valot     ", "lights    ")};
#define ICO 236 /* kahden merkin kuvat: pyssyt 0-3, tavarat 4-7 */
static const u8 PCOL[4] = {5, 14, 8, 4};

/* merkkivärit 8-15 olisivat monivärisiä, joten oranssin numero on keltainen */
static const u8 HCOL[4] = {5, 6, 7, 4};

static void hud_all(void) {
    hud_dirty = 255;
    hudp[0] = hudp[1] = hudp[2] = hudp[3] = 255;
}
static void hud_static(void) {
    clr_row(0, 1);
    clr_row(1, 1);
    hud_all();
}
/* rivi 0: numero, käytössä oleva tila kuvana, hp, kuumuus. Rivi 1: tilan nimi (viestit peittävät).
   Neljällä pelaajalla jokaisella on 10 merkkiä, ja rivillä 1 ovat aika ja tapot. */
static void hud_player(u8 n) {
    static u8 k, c, f, x, h;
    static Player *p;
    p = PP[n];
    f = hudp[n];
    hudp[n] = 0;
    x = hquad ? n * 10 : n ? 26 : 0;
    if (n > 1 && !hquad) return;
    if (p->on == OFF && !hquad) {
        if (f & H_HP) puts_at(x, 0, TR("tuli = mukaan ", "fire: also me "), 6);
        return;
    }
    if (f & H_HP) {
        SCR[x] = '1' + n;
        COLR[x] = HCOL[n];
        h = p->php >= 100 ? 32 : (p->php >> 2) + (p->php >> 4);
        c = p->php > 30 ? 5 : 2;
        if (p->on == OFF) puts_at(x + 1, 0, TR(" tuli?   ", " fire?   "), 6);
        else if (p->on == FALLEN) puts_at(x + 1, 0, hquad ? TR(" kaatui  ", " finish  ") : TR(" kaatui      ", " is finish   "), 2);
        else if (hquad) bar(x + 3, 0, h >> 1, 4, c);
        else bar(x + 3, 0, h, 8, c);
    }
    if (p->on != ALIVE) {
        if (!msg_t && !hquad) puts_at(x, 1, "          ", 1);
        return;
    }
    if (f & H_HEAT) {
        h = p->heat >> 3;
        c = p->overheat ? 2 : 7;
        if (hquad) bar(x + 7, 0, h - (h >> 2), 2, c);
        else bar(x + 11, 0, h, 3, c);
    }
    if (f & H_ITEM) {
        /* päivällä pyssy on kotelossa: himmeä */
        k = p->item ? 3 + p->item : p->gun;
        c = p->item ? 7 : phase == 1 ? 6 : 1;
        SCR[x + 1] = ICO + (k << 1);
        SCR[x + 2] = ICO + 1 + (k << 1);
        COLR[x + 1] = COLR[x + 2] = c;
        if (!msg_t && !hquad) puts_at(x, 1, p->item ? ITEMN[p->item] : GUNN[p->gun], c);
    }
}
/* yksi pelaaja ruudussa, vuorotellen: tilarivi ei ole kiireinen. Viestin jälkeen kaikki piirretään uudelleen */
static void hud_update(void) {
    static u8 k, q, x;
    for (q = 0; q < 4; ++q) {
        k = ((u8)frame + q) & 3;
        if (hudp[k]) { hud_player(k); break; }
    }
    if (!hud_dirty) return;
    if ((hud_dirty & H_PHASE) && !(hquad && msg_t)) {
        x = hquad ? 11 : TR(17, 14);
        if (phase == 2) {
            puts_at(x, hquad, TR("y]", "night"), 3);
            pnum(hquad ? 17 : 20, hquad, night, 2, 3);
        } else if (phase == 1) {
            puts_at(x, hquad, TR("pv", "  day"), 7);
            pnum(hquad ? 17 : 20, hquad, day_t / 50, 2, 7);
        } else puts_at(x, hquad, TR("     ", "        "), 7);
    }
    if ((hud_dirty & H_KILLS) && !msg_t) {
        x = hquad ? 23 : 17;
        for (q = 0; q < 5; ++q) { SCR[40 + x + q] = '0' + kdig[q]; COLR[40 + x + q] = 2; }
    }
    hud_dirty = 0;
}
static void msg(const char *s, u8 col, u8 t) {
    clr_row(1, col);
    puts_at((u8)(20 - (strlen(s) >> 1)), 1, s, col);
    msg_t = t;
}

#define PSTART (11 * 40 + 20)
static const u16 PST[4] = {PSTART, PSTART + 1, PSTART + 40, PSTART + 41}; /* reen lava on heti oikealla */
/* ---------------- maailma ---------------- */
#ifndef BOT /* KERNALin alle (c64.cfg): bottikäännöksessä siellä on botti */
#pragma code-name(push, "HI")
#endif
static u8 near_center(u8 x, u8 y) {
    return x > 15 && x < 25 && y > 7 && y < 15;
}
static void place_walk(u8 tile, u8 hpv, u8 n) {
    static u8 x, y, k, d;
    do {
        x = 2 + rnd() % 36;
        y = 2 + rnd() % 19;
    } while (near_center(x, y));
    for (k = 0; k < n; ++k) {
        if (!near_center(x, y)) {
            map[ROW[y] + x] = tile;
            hp[ROW[y] + x] = hpv;
        }
        d = rnd() & 3;
        if (d == 0 && x < 37) ++x;
        else if (d == 1 && x > 2) --x;
        else if (d == 2 && y < 20) ++y;
        else if (d == 3 && y > 2) --y;
    }
}
static void clear_area(u16 c) {
    static u8 k;
    map[c] = T_GRASS; hp[c] = 0;
    for (k = 0; k < 4; ++k) {
        if (map[c + NOFF[k]] != T_BEDROCK) { map[c + NOFF[k]] = T_GRASS; hp[c + NOFF[k]] = 0; }
    }
}
static void gen_try(void) {
    static u16 c;
    static u8 x, y, i, j, k;
    for (c = 0; c < NC; ++c) {
        map[c] = T_GRASS;
        hp[c] = 0;
        fl[c] = 0;
        occ[c] = 0;
        k = rnd() & 3;
        tv[c] = k == 3 ? 0 : k;
    }
    for (x = 0; x < 40; ++x) { map[x] = T_BEDROCK; map[ROW[22] + x] = T_BEDROCK; }
    for (y = 0; y < 23; ++y) { map[ROW[y]] = T_BEDROCK; map[ROW[y] + 39] = T_BEDROCK; }
    for (i = 0; i < 8; ++i) place_walk(T_ROCK, 120, 5 + (rnd() & 7));
    for (i = 0; i < 2; ++i) place_walk(T_WATER, 0, 8 + (rnd() & 7));
    for (i = 0; i < 30; ++i) place_walk(T_TREE, 60, 1);
    /* syntypisteet reunoille, ei keskilinjoille (muuten zombit tulevat suoraan tulilinjaan) */
    SPC[0] = ROW[1] + ((rnd() & 1) ? 3 + rnd() % 12 : 25 + rnd() % 12);
    SPC[1] = ROW[(rnd() & 1) ? 2 + rnd() % 6 : 15 + rnd() % 6] + 38;
    SPC[2] = ROW[21] + ((rnd() & 1) ? 3 + rnd() % 12 : 25 + rnd() % 12);
    SPC[3] = ROW[(rnd() & 1) ? 2 + rnd() % 6 : 15 + rnd() % 6] + 1;
    for (i = 0; i < 4; ++i) clear_area(SPC[i]);
    /* satunnainen aktivointijärjestys */
    for (i = 0; i < 4; ++i) spord[i] = i;
    for (i = 3; i > 0; --i) {
        j = rnd() % (i + 1);
        k = spord[i]; spord[i] = spord[j]; spord[j] = k;
    }
}
/* pääseekö jokaisesta luolasta tonttujen luo särkemättä mitään? Pelaaja ei voi rakentaa kiviä,
   joten kerran riittää. Leviää pyyhkäisyinä edestakaisin; fl on tässä vaiheessa vielä vapaa */
static u8 caves_open(void) {
    static u16 c;
    static u8 again, dir;
    fl[PSTART] = 1;
    dir = 0;
    do {
        again = 0;
        for (c = 40; c < NC - 40; ++c) {
            u16 n = dir ? NC - 1 - c : c;
            if (!fl[n] && map[n] < 16 && (fl[n - 1] | fl[n + 1] | fl[n - 40] | fl[n + 40])) fl[n] = again = 1;
        }
        dir ^= 1;
    } while (again);
    for (dir = 0; dir < 4; ++dir) if (!fl[SPC[dir]]) return 0;
    return 1;
}
static void gen_world(void) {
    do gen_try(); while (!caves_open());
    memset(fl, 0, NC);
}

#ifndef BOT
#pragma code-name(pop)
#endif
/* ---------------- räjähdykset ---------------- */
static void zkill(u8 i, u8 big);
void __fastcall__ zset_ch(u8 i); /* fast.s: merkki lajin, kunnon, suunnan ja askeleen mukaan */
void destroy_cell(u16 c);

/* ---------------- ketjutapot ja hidastus ---------------- */
static const char *const POPS[10] = {
    "kolme kinkkua!", "nyt kiehuu gl]gi!",
    "massamurha!", "joulukinkkuja!",
    "verijoulu!", "joulurauha rikottu!",
    "krampuskeitto!", "hiljainen y]!",
    "jouluduo!", "pukkiduo tappaa!"};
static const u8 DBL[16] = {0x00, 0x03, 0x0C, 0x0F, 0x30, 0x33, 0x3C, 0x3F, 0xC0, 0xC3, 0xCC, 0xCF, 0xF0, 0xF3, 0xFC, 0xFF};
static void bt_end(void) {
    if (!bt) return;
    bt = 0;
    bt_rest = 250;
    music_slow = 0;
    bordcol = 0;
}
static void combo_add(u16 c) {
    static u8 lv, x, y;
    combo_who |= shooter;
    combo_t = COMBO_GAP;
    ++combo_n;
    if (combo_n == 3) lv = 0;
    else if (combo_n == 5) lv = 1;
    else if (combo_n == 8) lv = 2;
    else if (combo_n == 12) lv = 3;
    else return;
    if (!bt && bt_rest) return; /* harvinaisena herkku */
    ++dbg_bt[lv];
    music_slow = 1;
    bt = 75;
    bordcol = 2;
    sfx(2, 0x20, 0x0a, 0x30, -1, 40, 10);
    if ((combo_who & (combo_who - 1)) && lv < 2) { ++dbg_bt[4]; lv = 8 + lv; }
    else lv = (lv << 1) + (rnd() & 1);
    pop_next = POPS[lv];
    if (pop_len) return; /* vanha pyyhitään ensin, paikka pysyy */
    y = (u8)(c / 40);
    x = (u8)(c - ROW[y]);
    pop_c = ROW[y > 4 ? y - 3 : y + 2] + x;
}
/* kirjain k kentälle; build = 1 tekee myös merkkikuviot */
static void pop_letter(u8 k, u8 build) {
    static u8 ch, i, j, q;
    static u8 *g, *d;
    static u16 c;
    q = 160 + (k << 2);
    if (build) {
        ch = pop_s[k];
        if (ch >= 0x40 && ch < 0x60) ch -= 0x40;
        g = CHR + ch * 8;
        d = CHR + (u16)q * 8;
        for (i = 0; i < 8; ++i) {
            j = i < 4 ? i << 1 : (i << 1) + 8; /* ylärivi: merkit 0-1, alarivi: 2-3 */
            ch = g[i];
            d[j] = d[j + 1] = DBL[ch >> 4];
            d[j + 8] = d[j + 9] = DBL[ch & 15];
        }
    }
    c = pop_c + (k << 1);
    FS[c] = q; FS[c + 1] = q + 1; FS[c + 40] = q + 2; FS[c + 41] = q + 3;
    FC[c] = FC[c + 1] = FC[c + 40] = FC[c + 41] = 2;
}
static void pop_erase(u8 k) {
    static u16 c;
    c = pop_c + (k << 1);
    draw(c); draw(c + 1); draw(c + 40); draw(c + 41);
}
static void pop_update(void) {
    static u8 k, x, y;
    if (!pop_len) {
        if (!pop_next) return;
        pop_s = pop_next;
        pop_next = 0;
        pop_len = strlen(pop_s);
        pop_i = 0;
        pop_t = 60;
        y = (u8)(pop_c / 40);
        x = (u8)(pop_c - ROW[y]);
        k = 39 - (pop_len << 1); /* suurin alkusarake */
        x = x > pop_len ? x - pop_len : 1;
        pop_c = ROW[y] + (x > k ? k : x ? x : 1);
    }
    if (pop_t && !pop_next) {
        if (pop_i < pop_len) { pop_letter(pop_i++, 1); return; }
        --pop_t;
        if ((pop_t & 3) == 0) for (k = 0; k < pop_len; ++k) pop_letter(k, 0); /* hirviöt kävelevät yli */
        return;
    }
    /* pois kirjain kerrallaan lopusta */
    pop_t = 0;
    if (pop_i) { pop_erase(--pop_i); if (pop_i) pop_erase(--pop_i); }
    if (!pop_i) { pop_c += pop_len; pop_len = 0; } /* pop_c takaisin keskikohdaksi */
}

void explode_q(u16 c, u8 r, u8 delay) {
    if (nexq >= NEXQ) return;
    exq_c[nexq] = c;
    exq_r[nexq] = r;
    exq_t[nexq] = delay;
    exq_o[nexq] = shooter;
    ++nexq;
}
/* osuma pelaajaan; ei kutsuta SWAPin sisältä */
static void hurt(u8 who, u8 d) {
    static Player *p;
    p = PP[who];
    if (p->on != ALIVE || p->pinv) return;
    p->php = p->php > d ? p->php - d : 0;
    p->pinv = 12;
    hudp[who] |= H_HP;
    blood(p->pc);
    flash_t = 2;
    S_HURT();
    if (shake < 4) shake = 4;
}
static u8 near_cell(u8 who, u8 cx, u8 cy) {
    static u8 ax, ay;
    ax = pcx[who]; ay = pcy[who];
    ax = ax > cx ? ax - cx : cx - ax;
    ay = ay > cy ? ay - cy : cy - ay;
    return ax > ay ? ax : ay;
}
/* vahinko d jokaiselle, joka on ruudussa tai sen vieressä */
static void hurt_near(u8 cx, u8 cy, u8 d) {
    static u8 k;
    for (k = 0; k < 4; ++k) if (pal[k] && near_cell(k, cx, cy) <= 1) hurt(k, d);
}
static void do_explode(u16 c, u8 r) {
    static s8 dx, dy;
    static u8 cx, cy, o, ad, k;
    static u16 n;
    cy = (u8)(c / 40);
    cx = (u8)(c - ROW[cy]);
    for (dy = -(s8)r; dy <= (s8)r; ++dy) {
        if ((s8)cy + dy < 1 || (s8)cy + dy > 21) continue;
        for (dx = -(s8)r; dx <= (s8)r; ++dx) {
            if ((s8)cx + dx < 1 || (s8)cx + dx > 38) continue;
            ad = (u8)((dx < 0 ? -dx : dx) + (dy < 0 ? -dy : dy));
            if (ad > r + (r >> 1)) continue;
            n = c + (s16)dy * 40 + dx;
            o = occ[n];
            if (o) {
                --o;
                /* singko (r=2) kaataa krampuksen ja tontun, ei peikkoa eikä lumiukkoa */
                k = (r == 2 ? 5 : r == 3 ? 24 : 10); /* valot kaatavat peikonkin */
                if (zh[o] <= k) zkill(o, 1);
                else { zh[o] -= k; if (zt[o] != T_GIANT) zset_ch(o); draw(n); }
            }
            /* tavalliset kuuset säästyvät, valokuuset syttyvät ketjussa */
            o = map[n];
            if (o == T_LIT || o == T_ROCK || o == T_BLOCK) {
                if (o != T_LIT && hp[n] > 70) { hp[n] -= 70; draw(n); }
                else destroy_cell(n);
            }
        }
    }
    /* vain lumiukon räjähdys satuttaa pelaajia */
    if (r == 1) hurt_near(cx, cy, 25);
    /* räjähdyssprite */
    SPTR[7] = 141;
    SPCOL(7) = 7;
    POKE(0xD01C, PEEK(0xD01C) | 128);
    POKE(0xD017, 128);
    POKE(0xD01D, 128);
    spos(7, 24 + cx * 8 + 4 - 24, 67 + cy * 8 + 4 - 21);
    spr_on(7);
    ex_t = 16;
    shake = 14;
    flash_t = 3;
    S_BOOM();
}
void destroy_cell(u16 c) {
    static u8 t;
    t = map[c];
    map[c] = T_RUBBLE;
    hp[c] = 0;
    fl[c] &= FL_KEEP;
    flow_dirty = 1;
    draw(c);
    gib(((c % 40) << 3) + 4, ((c / 40) << 3) + 4, 12, 140);
    if (t == T_LIT) explode_q(c, 3, 6);
}
static void exq_update(void) {
    static u8 i;
    i = 0;
    while (i < nexq) {
        if (--exq_t[i] == 0) {
            shooter = exq_o[i];
            do_explode(exq_c[i], exq_r[i]);
            shooter = 0;
            --nexq;
            exq_c[i] = exq_c[nexq];
            exq_t[i] = exq_t[nexq];
            exq_o[i] = exq_o[nexq];
            exq_r[i] = exq_r[nexq];
        } else ++i;
    }
    if (ex_t) {
        --ex_t;
        if (ex_t == 0) {
            spr_off(7);
            POKE(0xD01C, PEEK(0xD01C) & 127);
            POKE(0xD017, 0);
            POKE(0xD01D, 0);
        } else SPTR[7] = 141 + ((15 - ex_t) >> 2);
    }
}

/* valokuuset: lanka syttyy, kun hirviö tulee viereen; reilun sekunnin päästä pamahtaa */
static void lit_update(void) {
    static u8 k, t;
    static u16 c;
    if (!nlit) return;
    nlit = 0;
    for (k = 0; k < NLIT; ++k) {
        t = litt[k];
        if (!t) continue;
        ++nlit;
        c = litc[k];
        if (map[c] != T_LIT) { litt[k] = 0; continue; }
        if (t != 255) {
            litt[k] = --t;
            if (!t) destroy_cell(c);
            else if ((t & 3) == 0) { FC[c] = (t & 4) ? 8 + 2 : 8 + 7; if ((t & 7) == 0) S_THUD(); }
        } else if (((frame + k) & 7) == 0) {
            if (occ[c - 41] || occ[c - 40] || occ[c - 39] || occ[c - 1] || occ[c + 1] || occ[c + 39] || occ[c + 40] || occ[c + 41])
                litt[k] = 60;
        }
    }
}

/* ---------------- zombit ---------------- */
static void gocc(u8 i, u8 v) {
    static u8 k;
    static u16 c;
    for (k = 0; k < 4; ++k) { c = zc[i] + QOFF[k]; occ[c] = v; }
}
static void gdraw(u16 c) {
    static u8 k;
    for (k = 0; k < 4; ++k) draw(c + QOFF[k]);
}
static void zkill(u8 i, u8 big) {
    static u16 c;
    static u8 t, k, x, y;
    c = zc[i];
    t = zt[i];
    occ[c] = 0;
    if (t == T_GIANT) { gocc(i, 0); big = 1; blood(c + 41); }
    zt[i] = 255;
    for (k = 0; zlist[k] != i; ++k) ;
    zlist[k] = zlist[--nz];
    ++kills;
    combo_add(c);
    for (k = 4; ; --k) { if (++kdig[k] < 10) break; kdig[k] = 0; if (!k) break; }
    hud_dirty |= H_KILLS;
    fl[c] |= FL_BLOOD; /* kuolinpaikalle suoraan lammikko */
    blood(c);
    for (k = 0; k < 4; ++k) if (rnd() & 1) blood(c + NOFF[k]);
    if (big || t >= 2) for (k = 0; k < 4; ++k) if (rnd() & 1) blood(c + DOFF[(k << 1) + 1]);
    y = (u8)(c / 40);
    x = (u8)(c - ROW[y]);
    gib((x << 3) + 4, (y << 3) + 4, 10, 136 + (rnd() & 3));
    if (big || t >= 2) gib((x << 3) + 4, (y << 3) + 4, 2, 136 + (rnd() & 3));
    if (big) gib((x << 3) + 4, (y << 3) + 4, 8, 136 + (rnd() & 3));
    S_SPLAT();
    if (shake < 3) shake = 3;
    if (t == 3) explode_q(c, 1, 3);
    else if (map[c] == T_GRASS && !(fl[c] & FL_THING) && night < 7 && (rnd() < 7 || t == T_GIANT)) fl[c] |= FL_MED;
    if (t == T_GIANT) { gdraw(c); msg(TR("suurkrampus kaatui!", "suurkrampus is finish!"), 7, 60); }
    else draw(c);
}
void zhurt(u8 i, u8 dmg) {
    if (zh[i] <= dmg) { zkill(i, dmg > 1); return; }
    zh[i] -= dmg;
    if (ztm[i] < 40) ztm[i] += ZSTAG[zt[i]];
    S_HIT();
    if (zt[i] == T_GIANT) {
        static u8 k;
        static u16 c;
        gdraw(zc[i]);
        for (k = 0; k < 4; ++k) { c = zc[i] + QOFF[k]; tmp_add(c, FS[c], 8 + 1); }
        return;
    }
    bleed(zc[i]);
    zset_ch(i);
    tmp_add(zc[i], zch[i], 8 + 1);
}
/* piikit vahingoittavat; hp = ruumiita mahtuu vielä. Täysi kuoppa on vaaraton kasa, Suurkrampus tallaa kerralla */
static void spike_hit(u8 i, u16 c) {
    static u8 g;
    g = zt[i] == T_GIANT;
    fl[c] |= FL_BLOOD;
    zhurt(i, spike_dmg);
    if (map[c] != T_SPIKE || (!g && zt[i] != 255)) return;
    if (!g && --hp[c]) { draw(c); return; }
    map[c] = T_RUBBLE;
    hp[c] = 1; /* kasa ruumiita */
    flow_dirty = 1;
    draw(c);
}
#define inpbox(n) (fl[n] & FL_PBOX)
static u8 ztype(void) {
    static u8 k, b, n;
    k = rnd() & 63;
    n = night + (night < 3 ? 0 : (u8)(night - 2) * dif[team][D_T]); /* yö 1 krampuksia, 2 myös tonttuja ja lumiukkoja, 3 peikkoja */
    if (n > 12) n = 12;
    b = n < 3 ? 0 : (u8)(n * n) / 3; /* peikkoja: yö 4: 5/64, 8: 21/64, 12: 48/64 */
    if (k < b) return 2;
    if (n >= 2 && k < b + 8) return 3;
    if (n >= 2 && k < b + 8 + (n << 2)) return 1;
    return 0;
}
static void zspawn(void) {
    static u8 i, k, t;
    static u16 c;
    if (nalive && nz >= zmax[nalive - 1]) return; /* kenttä täynnä: ei turhia jakolaskuja joka ruutu */
    c = SPC[spord[rnd() % nspw]];
    t = ztype();
    if (gi_n && gi_t <= 1) { /* Suurkrampuksen vuoro: 2x2 ruutua luolasta sisäänpäin */
        t = T_GIANT;
        if (c == SPC[1]) --c;
        else if (c == SPC[2]) c -= 40;
        for (k = 0; k < 4; ++k) if (occ[c + QOFF[k]] || inpbox(c + QOFF[k])) return;
    }
    if (occ[c] || inpbox(c)) return;
    for (i = 0; i < MAXZ; ++i) if (zt[i] == 255) break;
    if (i == MAXZ) return;
    zt[i] = t;
    zh[i] = ZHP[t];
    zc[i] = c;
    zy[i] = (u8)(c / 40);
    zx[i] = (u8)(c - ROW[zy[i]]);
    ztm[i] = 10;
    zr[i] = 1;
    zfr[i] = 0;
    zfc[i] = (c % 40) > 20 ? 1 : 0;
    zlist[nz++] = i;
    --to_spawn;
    if (t == T_GIANT) {
        --gi_n;
        gi_t = gi_step;
        zfc[i] = 1;
        for (k = 0; k < 4; ++k) if (map[c + QOFF[k]] >= 16) destroy_cell(c + QOFF[k]);
        gocc(i, i + 1);
        gdraw(c);
        S_BOOM();
        msg(TR("suurkrampus tulee!", "now come suurkrampus!"), 2, 60);
        return;
    }
    if (gi_t > 1) --gi_t;
    zset_ch(i);
    occ[c] = i + 1;
    draw(c);
}
#define HUNT_R 6 /* näin läheltä hirviö huomaa tontun */
/* siirtää lentävää kuvaa (lahja, seinä) kaaressa kohti ruutua pr_c; 1 = perillä. n = 255: ei vapaata spriteä */
static u8 fly(u8 n, u8 dur, u8 pic) {
    static s16 dx;
    static s8 dy;
    dx = 23 + ((pr_c % 40) << 3) - pr_x;
    dy = (s8)((66 + (u8)(pr_c / 40) * 8 - pr_y) >> 1);
    pr_x += dx / (s8)pr_t;
    pr_y += (dy / (s8)pr_t) << 1;
    if (n != 255) {
        SPTR[n] = pic;
        SPCOL(n) = 7;
        spr_on(n);
        spos(n, pr_x, pr_y - (u8)(pr_t * (u8)(dur - pr_t)) / 4);
    }
    if (--pr_t) return 0;
    if (n != 255) spr_off(n);
    return 1;
}
#define RK_T 26
/* seinä lainaa viimeisen sisälmysspriten (moniväri pois lennon ajaksi) */
static void rock_on(void) {
    rk_on = 6;
    glife[2] = 0;
    POKE(0xD01C, PEEK(0xD01C) & ~64);
}
static void rock_off(void) {
    POKE(0xD01C, PEEK(0xD01C) | 64);
    rk_on = 0;
}
static void rock_update(void) {
    static u8 x, y;
    if (!rk_on || !fly(rk_on, RK_T, 158)) return;
    rock_off();
    y = (u8)(pr_c / 40);
    x = (u8)(pr_c - ROW[y]);
    S_BOOM();
    if (shake < 5) shake = 5;
    hurt_near(x, y, 10);
    /* seinä jää pystyyn, jos ruutu on vapaa */
    if ((map[pr_c] == T_GRASS || map[pr_c] == T_RUBBLE) && !occ[pr_c] && !inpbox(pr_c) && !in_bed(pr_c) && !(fl[pr_c] & FL_THING)) {
        map[pr_c] = T_BLOCK;
        hp[pr_c] = 60;
        fl[pr_c] &= FL_KEEP;
        flow_dirty = 1;
        draw(pr_c);
    } else gib((x << 3) + 4, (y << 3) + 4, 12, 140);
}
/* Suurkrampus: seuraa samaa kenttää kuin muut, mutta raivaa tieltään kaiken ja heittää repimänsä seinät */
static const s8 LEAD[4][2] = {{-40, -39}, {80, 81}, {-1, 39}, {2, 42}};
static void gstep(u8 i) {
    static u16 c, n;
    static u8 *f;
    static u8 d, k, j, best, dir, x, y, o;
    c = zc[i];
    x = zx[i]; y = zy[i];
    d = closest(x, y);
    k = cl_d;
    if (route[c] < 2 || k <= HUNT_R) zr[i] = 0;
    ztm[i] = ZSTEP[T_GIANT];
    if (k <= 1 || near_cell(d, x + 1, y + 1) <= 1) {
#ifdef BOT
        if (!PP[d]->pinv) dbg_dmg[4] += ZDMG[T_GIANT];
#endif
        hurt(d, ZDMG[T_GIANT]);
        zfr[i] ^= 1;
        gdraw(c);
        ztm[i] = 40;
        return;
    }
    if (zfc[i] && !rk_on && k > 3 && k < 13 && (rnd() & 1)) {
        --zfc[i];
        rock_on();
        pr_t = RK_T;
        pr_c = PP[d]->pc;
        pr_x = 27 + (x << 3);
        pr_y = 62 + (y << 3);
        S_THUD();
        ztm[i] = 90; /* huilaa heiton jälkeen: hyvä hetki ampua */
        return;
    }
    f = zr[i] ? route : flow_cur;
    best = 255;
    for (k = 0; k < 4; ++k) {
        for (j = 0; j < 4; ++j) {
            n = c + QOFF[k] + NOFF[j];
            if (f[n] < best && occ[n] != i + 1 && map[n] != T_BEDROCK) { best = f[n]; dir = j; }
        }
    }
    o = 1;
    for (k = 0; k < 4; ++k) if (f[c + QOFF[k]] <= best) o = 0;
    if (!o) {
        if (zr[i]) { zr[i] = 0; ztm[i] = 4; return; }
        /* ei alamäkeä: suoraan kohti */
        j = pcx[d];
        k = pcy[d];
        if (j < x) dir = 2;
        else if (j > x + 1) dir = 3;
        else dir = k < y ? 0 : 1;
    }
    o = 0;
    for (k = 0; k < 2; ++k) {
        n = c + LEAD[dir][k];
        if (map[n] == T_BEDROCK || (fl[n] & FL_PBOX)) return;
        j = occ[n];
        if (j && zt[j - 1] == T_GIANT) {
            /* toinen Suurkrampus edessä: satunnainen sivuaskel, jos siihen mahtuu */
            if (!zr[j - 1]) zr[i] = 0;
            ztm[i] = 8;
            if (o & 2) return;
            o = 2;
            dir = rnd() & 3;
            k = 255;
            continue;
        }
        j = map[n];
        if (j >= 16) {
            if (o & 2) return;
            if ((j == T_BLOCK || j == T_ROCK) && zfc[i] < 2) ++zfc[i];
            destroy_cell(n);
            o |= 1;
        }
    }
    if (o & 1) { S_THUD(); ztm[i] = 60; return; } /* seinä tainnuttaa hetkeksi */
    gocc(i, 0);
    /* pienemmät väistyvät: vaihtavat paikkaa selän taakse vapautuvaan ruutuun */
    for (k = 0; k < 2; ++k) {
        n = c + LEAD[dir][k];
        j = occ[n];
        if (!j) continue;
        n -= NOFF[dir] + NOFF[dir];
        occ[n] = j--;
        zc[j] = n;
        zy[j] = (u8)(n / 40);
        zx[j] = (u8)(n - ROW[zy[j]]);
    }
    zc[i] = c + NOFF[dir];
    if (dir == 0) --zy[i];
    else if (dir == 1) ++zy[i];
    else if (dir == 2) --zx[i];
    else ++zx[i];
    zfr[i] ^= 1;
    gocc(i, i + 1);
    gdraw(c);
    gdraw(zc[i]);
    for (k = 0; k < 2; ++k) {
        n = c + LEAD[dir][k];
        if (map[n] != T_SPIKE) continue;
        spike_hit(i, n);
        if (zt[i] == 255) return;
    }
}
static void zstep(u8 i) {
    static u16 c, bn;
    static u8 d, t, tm, r;
    ++dbg_steps;
    c = zc[i];
    t = zt[i];
    if (t == T_GIANT) { gstep(i); return; }
    tm = ZSTEP[t];
    if (zr[i]) { /* tonttu lähellä tai reitti lopussa: jahtaamaan */
        closest(zx[i], zy[i]);
        if (route[c] < 2 || cl_d <= HUNT_R) zr[i] = 0;
    }
    zs_r = zr[i];
    zs_c = c;
    zs_k = (u8)(frame + i) & 3;
    r = zscan();
    if (r == 4 && zs_r) { zr[i] = 0; ztm[i] = 4; return; }
    if (r == 0) {
        zr[i] = 0;
        /* hyökkää pelaajaan */
        d = closest(zx[i], zy[i]);
#ifdef BOT
        if (!PP[d]->pinv) dbg_dmg[t] += ZDMG[t];
#endif
        hurt(d, ZDMG[t]);
        zfr[i] ^= 1;
        zset_ch(i);
        draw(c);
        ztm[i] = 30;
        return;
    }
    if (r == 4) {
        /* ei reittiä (muurattu sisään): suoraan pelaajaa kohti, seinät rikki */
        static s8 ddx, ddy;
        d = closest(zx[i], zy[i]);
        ddx = (s8)(pcx[d] - zx[i]);
        ddy = (s8)(pcy[d] - zy[i]);
        if ((ddx < 0 ? -ddx : ddx) >= (ddy < 0 ? -ddy : ddy)) bn = ddx < 0 ? c - 1 : c + 1;
        else bn = ddy < 0 ? c - 40 : c + 40;
        if (map[bn] == T_BEDROCK || occ[bn] || inpbox(bn)) { ztm[i] = tm; return; }
        r = map[bn] >= 16 ? 2 : 1;
    } else bn = zs_bn;
    if (r == 3) {
        /* reittiläinen ja jahtaaja nokakkain odottaisivat toisiaan ikuisesti: reittiläinenkin jahtiin */
        if (zs_r && occ[bn] && !zr[occ[bn] - 1]) zr[i] = 0;
        ztm[i] = (tm >> 1) + (rnd() & 3);
        return;
    }
    if (r == 2) {
        /* hakkaa seinää */
        d = ZWALL[t];
        if (hp[bn] <= d) destroy_cell(bn);
        else { hp[bn] -= d; draw(bn); tmp_add(bn, FS[bn], 8 + 2); }
        S_THUD();
        zfr[i] ^= 1;
        zset_ch(i);
        draw(c);
        ztm[i] = 22;
        return;
    }
    /* liiku */
    occ[c] = 0;
    draw(c);
    if (bn == c + 1) { zfc[i] = 0; ++zx[i]; }
    else if (bn == c - 1) { zfc[i] = 1; --zx[i]; }
    else if (bn > c) ++zy[i];
    else --zy[i];
    zfr[i] ^= 1;
    zc[i] = bn;
    occ[bn] = i + 1;
    zset_ch(i);
    d = map[bn];
    if ((zh[i] << 1) <= ZHP[t] && d != T_WATER && d != T_SPAWN) fl[bn] |= FL_BLOOD;
    if (d == T_PIT || d == T_WATER) tm <<= 1;
    ztm[i] = tm;
    draw(bn);
    if (d == T_SPIKE) spike_hit(i, bn);
}
static void zombies_update(void) {
    static u8 k, i, n;
    n = zdec();
    for (k = 0; k < n; ++k) {
        i = zready[k];
        if (zt[i] != 255) zstep(i);
    }
}

/* ---------------- aamun reitti ----------------
   Lasketaan kerran, kun päivä alkaa, eikä muutu rakentamisesta: ansat voi suunnitella sen varteen.
   Hirviöt kulkevat sitä, kunnes huomaavat tontun, niitä ammutaan tai reitti loppuu. */
static void route_clear(void) {
    static u16 c;
    for (c = 0; c < NC; ++c) if (fl[c] & FL_PATH) { fl[c] &= ~FL_PATH; draw(c); }
}
static void route_make(void) {
    static u8 s, step, k, bd, d;
    static u16 c, n, bn;
    route_clear();
    memcpy(route, flow_cur, NC);
    for (s = 0; s < nspw; ++s) {
        c = SPC[spord[s]];
        for (step = 0; step < 250; ++step) {
            bd = 255;
            bn = c;
            for (k = 0; k < 4; ++k) {
                n = c + NOFF[k];
                d = map[n];
                if (route[n] >= route[c] || d == T_BEDROCK) continue;
                /* kenttä ei sisällä ruudun omaa hintaa: seinästä läpi vain, jos kierto on kalliimpi */
                d = d >= 16 ? (hp[n] >> 1) + 16 : 1;
                if (d > 63) d = 63;
                d = d > 254 - route[n] ? 254 : d + route[n];
                if (d < bd) { bd = d; bn = n; }
            }
            if (bn == c || (fl[bn] & FL_PATH)) break; /* perillä tai yhtyi toiseen reittiin */
            c = bn;
            fl[c] |= FL_PATH;
            draw(c);
        }
    }
}

/* ---------------- toiminnot ---------------- */
void __fastcall__ ray(u8 d); /* fast.s: yksi luotirata suuntaan d */
extern u8 ray_s; /* montako ruutua viimeisin rata eteni */
#pragma zpsym("ray_s")
void alert(void); /* fast.s: osuma tai läheltä piti kääntää reittiä kulkevan hirviön ampujan kimppuun */
static void fire_gun(void) {
    shooter = BIT[pi];
    ray(pl.pdir);
    if (pl.gun == G_SHOT) {
        alert();
        ray((pl.pdir + 1) & 7);
        ray((pl.pdir + 7) & 7);
    }
    shooter = 0;
    S_SHOT();
    SPCOL(pi) = 7;
    pl.fire_cd = GCD[pl.gun];
    pl.heat += GHEAT[pl.gun];
    if (pl.heat >= 100) { pl.heat = 100; pl.overheat = 1; S_HOT(); }
    hudp[pi] |= H_HEAT;
}
/* voiko kädessä olevaa tavaraa käyttää ruutuun c */
static u8 can_use(u16 c) {
    static u8 t;
    t = map[c];
    if (occ[c] || inpbox(c) || in_bed(c) || (t == T_GRASS && (fl[c] & FL_THING))) return 0;
    switch (pl.item) {
    case I_SHOVEL:
        return t == T_GRASS || t == T_RUBBLE || t == T_SPIKE || t == T_ROCK || t == T_BLOCK;
    case I_LIGHT:
        return t == T_TREE;
    case I_SPIKE:
    case I_BLOCK:
        return t == T_GRASS || t == T_RUBBLE || t == T_PIT;
    }
    return 0;
}
static void drop_item(void) {
    pl.item = I_NONE;
    pl.placing = 0;
    hudp[pi] |= H_ITEM;
}
static void use_item(u16 c) {
    static u8 t, k;
    t = map[c];
    if (pl.item == I_SHOVEL) {
        if (t >= 16) {
            tmp_add(c, 140, 8 + 1);
            S_DIG();
            if (hp[c] > 30) { hp[c] -= 30; draw(c); return; }
            map[c] = T_GRASS;
        } else map[c] = T_PIT;
        hp[c] = 0;
#ifdef BOT
        ++bot_put[pi][I_SHOVEL];
#endif
    } else {
        switch (pl.item) {
        case I_SPIKE: map[c] = T_SPIKE; hp[c] = spike_cap; break;
        case I_BLOCK: map[c] = T_BLOCK; hp[c] = 120; break;
        default:
            for (k = 0; k < NLIT; ++k) if (!litt[k]) break;
            if (k == NLIT) { S_DENY(); return; }
            litc[k] = c;
            litt[k] = 255;
            nlit = 1;
            map[c] = T_LIT;
        }
        S_BUILD();
        hudp[pi] |= H_ITEM;
#ifdef BOT
        ++bot_put[pi][pl.item];
#endif
        pl.item = I_NONE; /* yksi kerrallaan: seuraava reestä */
    }
    fl[c] &= FL_KEEP;
    flow_dirty = 1;
    draw(c);
    if (pl.item == I_SHOVEL) S_DIG();
}

/* ---------------- pelaaja ---------------- */
/* fast.s */
void __fastcall__ move(u8 d);   /* pikseli suuntaan 0 = x+, 1 = x-, 2 = y+, 3 = y-; liukuu kohti käytävää */
void calc_pbox(void);           /* rungon alla olevien ruutujen FL_PBOX-merkit, jos ruudut vaihtuivat */
void share_pbox(void);          /* muiden pelaajien merkit takaisin (saattoivat olla samoja) */
void pl_cell(void);             /* pcx, pcy, pl.pc */
void __fastcall__ pl_sprite(u8 pic);
u8 __fastcall__ cool(u8 fire);  /* kuumuus ja suoja-aika ruudun eteenpäin, 1 = palkki muuttui */
/* avaa lahjan ruudussa pl.pc: pyssy tupsahtaa viereen, sivuun kulkusuunnasta,
   joten ei-toivottua ei poimi vahingossa kävelemällä eteenpäin */
static void open_gift(void) {
    static const u8 TURN[8] = {2, 6, 3, 5, 1, 7, 4, 0};
    static u8 k, g;
    static u16 c;
    for (k = 0; k < 8; ++k) {
        c = pl.pc + DOFF[(pl.pdir + TURN[k]) & 7];
        if (map[c] == T_GRASS && !occ[c] && !inpbox(c) && !in_bed(c) && !(fl[c] & FL_THING)) break;
    }
    if (k == 8) return; /* ei tilaa: lahja jää odottamaan */
    do g = 1 + (rnd() & 3); while (g >= NGUN || g == pl.gun);
    hp[c] = g;
    fl[c] |= FL_GUN;
    draw(c);
    fl[pl.pc] &= ~FL_GIFT;
    if (ngift) --ngift;
    draw(pl.pc);
    S_BELL();
    msg(GUNN[g], 4, 60);
}
/* pelaajan kohdemerkki pois kentältä */
static void cur_off(void) {
    static u16 c;
    c = curc[pi];
    curc[pi] = 0;
    if (c) draw(c);
}
static void player_update(void) {
    static u8 d, d2, steps, s, t, w, f, fire, fpress, spr;
    static s8 dx, dy;
    static u16 opc;
    pmoving = 0;
    w = quad; /* 1 = ensin edellinen ruutu, jossa ei ollut vuoroa */
    fire = pl.ojoy;
    for (;;) {
        if (!w) fire = pl.joy;
        f = (u8)frame - w;
        d = JDIR[fire & 15];
        fire &= 16;
        if (d != 255) {
            pmoving = 1;
            /* yöllä tuli pohjassa katse pysyy, päivällä vain tavaraa käyttäessä */
            if (!fire || (phase == 1 && !pl.placing)) pl.pdir = d;
            dx = DX[d];
            dy = DY[d];
            t = map[pl.pc];
            steps = 1 + ((f & 3) == 0);
            if (t == T_WATER || bt) steps = f & 1; /* hidastuksessa puoli vauhtia */
            for (s = 0; s < steps; ++s) {
                if (dx) move(dx < 0);
                if (dy) move(dy < 0 ? 3 : 2);
            }
            if ((f & 7) == 0) pl.panim ^= 1;
        }
        if (!w) break;
        w = 0;
    }
    fpress = (fire && !(pl.ojoy & 16)) || pl.edge;
    fire |= pl.edge; /* väliin jäänyt lyhyt painallus */
    opc = pl.pc;
    pl_cell();
    calc_pbox();
    if (pl.pc != opc) {
        flow_dirty = 1;
        if (map[pl.pc] == T_GRASS) {
            if (fl[pl.pc] & FL_GIFT) open_gift();
            else if (fl[pl.pc] & FL_GUN) {
                pl.gun = hp[pl.pc];
                hp[pl.pc] = 0;
                fl[pl.pc] &= ~FL_GUN;
                draw(pl.pc);
                hudp[pi] |= H_ITEM;
                S_PICK();
            }
        }
        if (fl[pl.pc] & FL_MED) {
            fl[pl.pc] &= ~FL_MED;
            pl.php = pl.php > 70 ? 100 : pl.php + 30;
            hudp[pi] |= H_HP;
            draw(pl.pc);
            S_PICK();
        }
    }
    /* päivällä tuli käyttää kädessä olevaa tavaraa, yöllä se ampuu */
    w = 0; /* 1 = pyssy oli valmis jo edellisessä ruudussa: seuraava laukaus vastaavasti aiemmin */
    if (pl.fire_cd && !--pl.fire_cd) w = quad;
    else if (quad && pl.fire_cd) --pl.fire_cd;
    t = 5; /* sama tavaran käytölle */
    if (pl.act_cd && !--pl.act_cd) t -= quad;
    else if (quad && pl.act_cd) --pl.act_cd;
    if (pl.item) {
        /* kohde mitataan rungon etureunasta: ruuturajalla seisova osuisi muuten itseensä */
        dx = DX[pl.pdir];
        dy = DY[pl.pdir];
        d = dy > 0 ? (u8)((pl.py + 2) >> 3) + 1 : dy < 0 ? (u8)((pl.py - 3) >> 3) - 1 : (u8)(pl.py >> 3);
        tcell = ROW[d] + (dx > 0 ? ((pl.px + 2) >> 3) + 1 : dx < 0 ? ((pl.px - 3) >> 3) - 1 : pl.px >> 3);
    }
    tcell_ok = pl.item ? can_use(tcell) : 0;
    if (fpress) pl.placing = tcell_ok;
    if (!fire) pl.placing = 0;
    if (pl.placing) {
        if (tcell_ok && !pl.act_cd) { use_item(tcell); pl.act_cd = t; }
    } else if (phase == 1) {
        if (fpress) S_DENY();
    } else if (fire && !pl.fire_cd && !pl.overheat) { fire_gun(); pl.fire_cd -= w; }
    if ((u8)(pl.fire_cd + 1) < GCD[pl.gun] || !pl.fire_cd) SPCOL(pi) = pl.pinv & 2 ? 2 : PCOL[pi];
    /* jäähdytys */
    w = cool(fire);
    if (quad) w |= cool(fire);
    if (w) hudp[pi] |= H_HEAT;
    /* sprite */
    if (pl.pdir == 6) spr = 132;
    else if (pl.pdir == 2) spr = 134;
    else if (pl.pdir >= 3 && pl.pdir <= 5) spr = 130;
    else spr = 128;
    pl_sprite(pmoving ? spr + pl.panim : spr);
    /* kannettava tavara kohderuudussa: vihreä = tuli asettaa */
    if (pmc && pl.item) {
        if (curc[pi] != tcell) { cur_off(); curc[pi] = tcell; }
        if (((u8)frame & 31) < 22) {
            FS[tcell] = CURCH + pl.item;
            FC[tcell] = tcell_ok ? 5 : 2;
        } else draw(tcell); /* vilahtaa, jotta alla oleva näkyy */
        return;
    }
    if (curc[pi]) cur_off();
    if (pmc) return;
    d2 = 2 + pi;
    if (pl.item) {
        spos(d2, 24 + ((tcell - ROW[d]) << 3) - 1, (u8)(67 + (d << 3) - 1));
        SPTR[d2] = 144 + pl.item;
        SPCOL(d2) = tcell_ok ? 5 : 2;
        spr_on(d2);
    } else spr_off(d2);
}
/* asettaa pelaajan pl kentälle ruutuun c */
static void place_player(u16 c, u8 h) {
    static u8 y;
    if (map[c] >= 16) { map[c] = T_GRASS; hp[c] = 0; flow_dirty = 1; draw(c); }
    y = (u8)(c / 40);
    pl.px = ((c - ROW[y]) << 3) + 4;
    pl.py = (y << 3) + 4;
    pl.pc = c;
    pl.sig[0] = 255;
    if (pl.on != ALIVE) {
        pl.pbox[0] = pl.pbox[1] = pl.pbox[2] = pl.pbox[3] = c;
        ++nalive;
    }
    pl.on = ALIVE;
    pal[pi] = 1;
    pl_cell();
    if (pi > 1) {
        spr_off(2); /* kohderuutujen spritet pelaajille */
        spr_off(3);
        pmc |= BIT[pi];
        POKE(0xD01C, PEEK(0xD01C) | pmc);
        if (!hquad) { hquad = 1; msg_t = 0; hud_static(); }
    }
    pl.php = h;
    pl.pinv = 50;
    pl.heat = pl.overheat = 0;
    pl.fire_cd = pl.act_cd = 10;
    pl.pdir = pi & 1 ? 4 : 0;
    pl.placing = 0;
    calc_pbox();
    drop_item();
    hudp[pi] |= H_HP | H_HEAT | H_ITEM;
    flow_dirty = 1;
}
/* kaatunut pois kentältä */
static void fall_player(void) {
    static u8 k;
    pl.on = FALLEN;
    pal[pi] = 0;
    --nalive;
    for (k = 0; k < 4; ++k) fl[pl.pbox[k]] &= ~FL_PBOX;
    share_pbox();
    drop_item();
    hudp[pi] |= H_HP | H_HEAT;
    pl.heat = 0;
    flow_dirty = 1;
    for (k = 0; k < NG; ++k) gib(pl.px, pl.py, k & 1 ? 2 : 10, 136 + (k & 3));
    cur_off();
    spr_off(pi);
    if (pi > 1) {
        pmc &= ~BIT[pi];
        POKE(0xD01C, PEEK(0xD01C) & ~BIT[pi]);
    } else if (!pmc) spr_off(2 + pi);
    S_BOOM();
    shake = 20;
}

/* ---------------- reki: tuo tavarat ylhäältä ---------------- */
static const char *const SLMSG[5] = {
    "", TR("lapio! tuli kaivaa", "shovel! with fire you dig"),
    TR("piikit! hae yksi, aseta", "spikes! you take one and put"),
    TR("sein[t! hae yksi, aseta", "walls! you take one and put"),
    TR("valot! hae, vie kuuseen", "lights! you take, put to spruce")};
/* heitettävän lahjan putoamispaikka reen ympäriltä, ei reitille */
static u8 gift_cell(void) {
    static u8 k, x, y;
    for (k = 0; k < 60; ++k) {
        x = 12 + rnd() % 17;
        y = 7 + (rnd() & 7);
        pr_c = ROW[y] + x;
        if (map[pr_c] == T_GRASS && !occ[pr_c] && !in_bed(pr_c) && !(fl[pr_c] & (FL_THING | FL_PATH | FL_PBOX))) return 1;
    }
    return 0;
}
/* lavan merkkikuviot: tyhjä pohja, tavarat niiltä paikoilta, joilla niitä on */
static void bed_chars(void) {
    static u8 i, m;
    static const u8 *e, *f;
    static u8 *d;
    d = CHR + BEDCH * 8;
    e = bedch;
    f = bedch + 24 + sl_item * 48;
    for (i = 0; i < 48; ++i) {
        if (!(i & 7)) { /* sarake 0 = vasen paikka, 1 = kumpaakin, 2 = oikea */
            if (i == 8 || i == 32) m = (sl_b & 1 ? 0xC0 : 0) | (sl_b & 2 ? 0x3F : 0);
            else if (i == 16 || i == 40) m = sl_b & 2 ? 0xFF : 0;
            else m = sl_b & 1 ? 0xFF : 0;
        }
        d[i] = (f[i] & m) | (e[i] & ~m);
    }
    memcpy(d + 48, e + 48, 24);
}
static void bed_draw(u8 on) {
    static u8 k;
    static u16 c;
    sl_tile = on;
    c = BEDC;
    for (k = 0; k < 3; ++k) { draw(c); draw(c + 1); draw(c + 2); c += 40; }
}
static void sleigh_call(u8 item) {
    static u8 k;
    sl_item = item;
    sl_st = SL_IN;
    sl_t = SL_FLY;
    sl_x = SL_LANDX + 2 * SL_FLY;
    sl_y = SL_LANDY - 2 * SL_FLY;
    sl_b = 3;
    pr_t = 0;
    for (k = 0; k < NG; ++k) glife[k] = 0;
    /* porot 4-5, pukki 6, lava 7 ilmassa */
    POKE(0xD01C, MCOL | 128 | pmc);
    SPTR[6] = 151;
    SPTR[7] = 153 + item;
    SPCOL(4) = SPCOL(5) = 8;
    SPCOL(6) = 1;
    SPCOL(7) = 7;
    S_BELL();
}
static void sleigh_off(void) {
    if (!sl_st) return;
    sl_st = SL_OFF;
    if (sl_tile) bed_draw(0);
    POKE(0xD015, PEEK(0xD015) & ~0xF0);
    POKE(0xD01C, MCOL | pmc);
}
/* pelaaja pl lavan päällä: tavara kohdalta käteen, vanha erilainen vaihtuu */
static void sleigh_take(void) {
    static u8 b, x;
    if (pl.on != ALIVE || sl_st != SL_PARK || !sl_b || pl.item == sl_item || pl.placing) return;
    if (sl_b != 3 && sl_last == pi && sl_age) return;
    if (pl.px > 202 || (u8)pl.py < 78 || (u8)pl.py > 100) return;
    x = (u8)pl.px;
    if (x >= 174 && x <= 190 && (sl_b & 1)) b = 1;
    else if (x >= 186 && (sl_b & 2)) b = 2;
    else return;
    pl.item = sl_item;
    if (sl_b == 3) sl_rt = SL_RESP;
    sl_b ^= b;
    bed_chars();
    sl_last = pi;
    hudp[pi] |= H_ITEM;
    S_PICK();
}
/* lahja lentää kaaressa reestä maahan. Reki on vielä maassa, joten lavan sprite 7 on vapaa */
static void parcel_update(void) {
    if (pr_n && !pr_t && ngift < MAXGIFT && gift_cell()) {
        --pr_n;
        pr_t = 18;
        pr_x = sl_x + 80;
        pr_y = sl_y;
    }
    if (!pr_t) return;
    if (!fly(ex_t ? 255 : 7, 18, 152)) return;
    if (map[pr_c] != T_GRASS || (fl[pr_c] & FL_THING)) return;
    fl[pr_c] |= FL_GIFT;
    ++ngift;
    draw(pr_c);
    S_THUD();
}
static void sleigh_update(void) {
    static u8 a;
    if (!sl_st) return;
    a = 149;
    if (sl_st == SL_PARK) {
        if (sl_age) --sl_age;
        if (sl_b != 3 && --sl_rt == 0) { sl_b |= sl_b & 1 ? 2 : 1; bed_chars(); sl_age = 3; sl_rt = SL_RESP; }
        if (sl_t == SL_THROW && sl_item == I_LIGHT) { /* valot ovat päivän viimeinen lasti */
            pr_n = nalive < 2 ? 2 : nalive < 4 ? 3 : 4;
            POKE(0xD01C, PEEK(0xD01C) & 127);
        }
        parcel_update();
    } else {
        sl_x -= 2;
        if (sl_st == SL_IN) sl_y += 2; else sl_y -= 2;
        a += (frame >> 2) & 1;
    }
    SPTR[4] = SPTR[5] = a;
    spos(4, sl_x, sl_y);
    spos(5, sl_x + 24, sl_y);
    spos(6, sl_x + 48, sl_y);
    POKE(0xD015, PEEK(0xD015) | 0x70);
    if (!sl_tile && !ex_t) { spos(7, sl_x + 72, sl_y - 1); spr_on(7); }
    if (--sl_t == 0) {
        if (sl_st == SL_IN) {
            sl_st = SL_PARK;
            sl_t = SLPARK[crew][sl_item];
            bed_chars();
            bed_draw(1);
            if (!ex_t) spr_off(7);
            S_THUD();
            msg(SLMSG[sl_item], 7, 100);
            if (sl_item != I_SHOVEL) { /* lapio oli lainassa seuraavaan rekeen asti */
                for (a = 0; a < 4; ++a) if (PP[a]->item == I_SHOVEL) {
                    PP[a]->item = I_NONE;
                    PP[a]->placing = 0;
                    hudp[a] |= H_ITEM;
                }
            }
        } else if (sl_st == SL_PARK) {
            sl_st = SL_OUT;
            sl_t = SL_FLY;
            pr_n = pr_t = 0;
            POKE(0xD01C, PEEK(0xD01C) | 128);
            SPTR[7] = 153;
            SPCOL(7) = 7;
            bed_draw(0);
            S_BELL();
        } else sleigh_off();
    }
}

/* ---------------- vaiheet ---------------- */
static void set_spawners(u8 n) {
    static u8 i;
    static u16 c;
    nspw = n;
    for (i = 0; i < 4; ++i) {
        c = SPC[spord[i]];
        if (i < n) {
            if (map[c] != T_SPAWN) { map[c] = T_SPAWN; hp[c] = 0; if (!occ[c]) draw(c); flow_dirty = 1; }
        }
    }
}
static u8 spawners_for(u8 n) {
    return n <= 1 ? 1 : n <= 3 ? 2 : n <= 5 ? 3 : 4;
}
/* poimimattomat pyssyt katoavat yöksi, ettei väistellessä astu niihin; reitti piiloon */
static void guns_melt(void) {
    static u16 c;
    for (c = 0; c < NC; ++c) {
        if (fl[c] & FL_GUN) { fl[c] &= ~FL_GUN; hp[c] = 0; }
        else if (!(fl[c] & FL_PATH)) continue;
        draw(c);
    }
}
static void start_night(void) {
    static u8 *d;
    static u8 k, n;
    static u16 a;
    ++night;
    phase = 2;
    sleigh_off();
    flow_dirty = 1;
    guns_melt();
    team = 0;
    for (k = 0; k < 4; ++k) {
        PP[k]->item = I_NONE; /* yöllä käsissä on pyssy */
        PP[k]->placing = 0;
        if (PP[k]->on) ++team;
    }
    --team;
    set_spawners(spawners_for(night));
    d = dif[team];
    n = night > 20 ? 20 : night;
    a = d[D_N0] + (u16)n * d[D_NK];
    to_spawn = a > 200 ? 200 : a;
    k = n * d[D_IK] + d[D_IMIN];
    spawn_int = k < d[D_I0] ? d[D_I0] - (u8)(n * d[D_IK]) : d[D_IMIN];
    gi_n = n < d[D_G0] ? 0 : 1 + ((u8)((n - d[D_G0]) * d[D_GK]) >> 1);
    gi_t = gi_step = to_spawn / (gi_n + 1);
    spawn_t = 60;
    fade_t = 32;
    fade_dir = 1;
    hud_all();
    music_fast = night > 3;
    music_start(NSONG[(u8)(night - 1) % 3]);
    msg(TR("y]! krampukset tulevat!", "now is night. krampus come!"), 2, 90);
}
static void day_begin(u16 el) { /* el ruutua päivän alusta */
    crew = nalive - 1;
    day_t = DAY_T[crew] - el;
    music_fast = crew; /* askelta nopeammin: päivän kappaleiden loput osuvat iltaan lyhyempänäkin päivänä */
}
/* aamulla: +40 hp ja kaatunut herää 50:llä. Yöstä 4 alkaen apu hupenee ja yöstä 7 karkkikepitkin loppuvat, jottei hyvä porukka jatka loputtomiin */
static void dawn_player(u16 c) {
    static u8 h;
    h = night < 4 ? 40 : night < 7 ? 70 - night * 10 : 0;
    if (pl.on == FALLEN) place_player(c, h + 10);
    else if (pl.on == ALIVE) {
        pl.php = pl.php > 100 - h ? 100 : pl.php + h;
        hudp[pi] |= H_HP;
    }
}
static void grow_trees(u8 n) {
    static u8 x, y, tries;
    static u16 c;
    for (tries = 40; n && tries; --tries) {
        x = 2 + rnd() % 36;
        y = 2 + rnd() % 19;
        c = ROW[y] + x;
        if (map[c] != T_GRASS || near_center(x, y) || inpbox(c) || (fl[c] & FL_THING)) continue;
        map[c] = T_TREE;
        hp[c] = 60;
        fl[c] &= FL_KEEP;
        draw(c);
        --n;
    }
}
static void start_day(void) {
    static u8 k;
    if (rk_on) { spr_off(rk_on); rock_off(); }
    phase = 1;
    ++nightsurv;
    dawn_player(PSTART);
    for (k = 1; k < 4; ++k) {
        SWAP(k);
        dawn_player(PST[k]);
        SWAP(k);
    }
    day_begin(0);
    grow_trees(3);
    set_spawners(spawners_for(night + 1));
    route_clear();
    route_dirty = 1;
    fade_t = 32;
    fade_dir = 0;
    hud_all();
    music_next = DSONG[night % 3]; /* fanfaarin jälkeen */
    music_queue = M_DAWN; /* alkaa seuraavalta iskulta yön kappaleen tahdissa */
    msg(TR("aamu! +40hp", "okay, now is morning. +40hp"), 7, 80);
}
static const u8 FADEN[4] = {15, 12, 11, 0};
static void recolor_grass(void) {
    static u16 c;
    static u8 *f, *m2;
    f = FC;
    m2 = map;
    for (c = 0; c < NC; ++c) {
        if (m2[c] == T_GRASS && !occ[c] && !(fl[c] & (phase == 1 ? FL_THING | FL_PATH : FL_THING))) f[c] = grasscol;
    }
}
static void fade_update(void) {
    static u8 k;
    if (!fade_t) return;
    --fade_t;
    k = (u8)((31 - fade_t) >> 3);
    if (!fade_dir) k = 3 - k;
    fieldbg = basebg = FADEN[k];
    if (fade_t == 16) {
        grasscol = 8 + 1;
        recolor_grass();
    }
    if (fade_t == 0) {
        bordcol = fade_dir ? 0 : 12;
        hudbg = 0;
    }
}

static void game_init(void) {
    static u8 i, k;
    flow_reset();
    gen_world();
    for (i = 0; i < MAXZ; ++i) zt[i] = 255;
    nz = 0;
    night = 0;
    nightsurv = 0;
    kills = 0;
    memset(kdig, 0, 5);
    tmp_clear();
    nexq = 0;
    bt = bt_rest = combo_n = combo_t = combo_who = shooter = pop_len = 0;
    pop_next = 0;
    rk_on = 0;
    ngift = 0;
    memset(route, 255, NC);
    ex_t = 0;
    sl_st = SL_OFF;
    sl_tile = 0;
    msg_t = 0;
    shake = flash_t = 0;
    for (i = 0; i < NLIT; ++i) litt[i] = 0;
    for (i = 0; i < NG; ++i) glife[i] = 0;
    POKE(0xD015, 0);
    POKE(0xD017, 0);
    POKE(0xD01D, 0);
    POKE(0xD01C, MCOL);
    pmc = 0;
    phase = 1;
    set_spawners(1);
    fieldbg = basebg = 15;
    grasscol = 8 + 1;
    bordcol = 12;
    hudbg = 0;
    fade_t = 0;
    draw_all();
    hquad = pn[1].on || pn[2].on;
    hud_static();
    /* kaikki ensin pois, ettei vanhan pelin ruutuja merkitä uudelle kentälle */
    nalive = quad = i = 0;
    for (k = 0; k < 4; ++k) {
        if (PP[k]->on) i |= BIT[k];
        PP[k]->on = OFF;
        PP[k]->gun = G_PISTOL;
        pal[k] = 0;
        curc[k] = 0;
    }
    if (i & 1) place_player(PSTART, 100);
    for (k = 1; k < 4; ++k) {
        if (!(i & BIT[k])) continue;
        SWAP(k);
        place_player(PST[k], 100);
        SWAP(k);
    }
    day_begin(0);
    route_dirty = 1;
    music_start(M_DAY);
    msg(TR("pukki tuo tavaraa: hae reest[", "now santa come. you take from sleigh"), 1, 50);
}

#ifdef BOT
#include "bot.h"
#endif
#define PORT2() ((~PEEK(0xDC00)) & 0x1F)
#define PORT1() ((~PEEK(0xDC01)) & 0x1F)
/* pelaajat 3-4: neljän pelaajan sovitin käyttäjäportissa (Protovision / CGA). PB7 valitsee ohjaimen: suunnat PB0-3,
   ohjaimen 3 tuli PB4 ja 4:n PB5. Ilman sovitinta linjat lukevat ykköstä eli mitään ei paineta. */
extern u8 adj[2]; /* sys.s: C-kääntäjä jättäisi portin luvun pois, koska siihen juuri kirjoitettiin */
void read_adapter(void);
/* pl = pelaaja 1 (portti 2), pn[0] = pelaaja 2 (portti 1) */
#define EDGE(p) (p.edge = (p.joy & 16) && !(p.ojoy & 16) ? 16 : 0)
void read_sticks(void) {
    pl.edge = pn[0].edge = pn[1].edge = pn[2].edge = 0;
    if (quad) { /* pari, jolla ei ollut vuoroa edellisessä ruudussa: tulen painallus talteen */
        if ((u8)frame & 1) { EDGE(pn[1]); EDGE(pn[2]); }
        else { EDGE(pl); EDGE(pn[0]); }
    }
    pl.ojoy = pl.joy;
    pn[0].ojoy = pn[0].joy;
    pn[1].ojoy = pn[1].joy;
    pn[2].ojoy = pn[2].joy;
    if (dbg_mode) {
        if (dbg_mode == 1) { /* botti (2) kirjoittaa ohjaimet itse */
            pl.joy = dbg_joy[0];
            pn[0].joy = dbg_joy[1];
            pn[1].joy = dbg_joy[2];
            pn[2].joy = dbg_joy[3];
        }
        return;
    }
    pl.joy = PORT2();
    pn[0].joy = PORT1();
    read_adapter();
    pn[1].joy = adj[0];
    pn[2].joy = adj[1];
}
/* 1 = joku painoi tulta juuri nyt: tulee mukaan (on = ALIVE) */
static u8 fire_joins(void) {
    static u8 k, r;
    static Player *p;
    r = 0;
    for (k = 0; k < 4; ++k) {
        p = PP[k];
        if ((p->joy & 16) && !(p->ojoy & 16)) { p->on = ALIVE; r = 1; }
    }
    return r;
}
/* pelaaja pl: liittyminen tulella milloin vain, muuten ohjaus */
static void player_turn(void) {
    if (pl.on == ALIVE) {
        player_update();
        sleigh_take();
    } else if (pl.on == OFF && phase < 3 && !occ[PST[pi]] && (((pl.joy & 16) && !(pl.ojoy & 16)) || pl.edge)) {
        place_player(PST[pi], 100);
        S_PICK();
        /* mukaan ennen päivän ensimmäistä rekeä: päivä vaihtuu isomman porukan päiväksi */
        if (phase == 1 && DAY_T[crew] - day_t < SLCALL[crew][1]) day_begin(DAY_T[crew] - day_t);
    }
}

static void game_update(void) {
    static u8 k, kend, tick;
    ++frame;
    ++dbg_frames;
    if (dbg_cmd == 1) { dbg_cmd = 0; draw_all(); flow_dirty = 1; if (phase == 1) route_dirty = 1; }
    read_sticks();
#ifdef BOT
    if (dbg_mode == 2) {
        /* jokainen botti joka toisessa ruudussa: parittomissa pelaajat 1 ja 3, parillisissa 2 ja 4 */
        for (k = ((u8)frame + 1) & 1; k < 4; k += 2) {
            if (k && PP[k]->on != ALIVE) continue;
            if (k) SWAP(k);
            __asm__("sei");
            POKE(1, 0x34); /* etäisyyskentät ovat I/O:n alla */
            bot();
            POKE(1, 0x35);
            __asm__("cli");
            if (k) SWAP(k);
        }
    }
#endif
    quad = nalive > 2;
    k = 0;
    kend = 4;
    if (quad) { k = ((u8)frame & 1) << 1; kend = k + 2; }
    if (!k) { player_turn(); k = 1; }
    for (; k < kend; ++k) {
        if (!pal[k] && (PP[k]->on != OFF || phase >= 3 || !((PP[k]->joy | PP[k]->edge) & 16))) continue;
        SWAP(k);
        player_turn();
        SWAP(k);
    }
    /* hidastus: maailma etenee joka neljännessä ruudussa, pelaajat puolella vauhdilla ja ampuvat täyttä */
    tick = !bt || !(frame & 3);
    if (tick) {
        zombies_update();
        gib_update();
        lit_update();
        exq_update();
        rock_update();
        if (combo_t && --combo_t == 0) combo_n = combo_who = 0;
        if (bt_rest && !bt) --bt_rest;
    }
    if (!bt || (frame & 1)) tmp_update();
    if (bt && --bt == 0) { bt = 1; bt_end(); }
    pop_update();
    sleigh_update();
    sfx_update();
    fade_update();
    /* vesianimaatio */
    if ((frame & 15) == 0) memcpy(CHR + 75 * 8, (frame & 16) ? waterA : CHR + 76 * 8, 8);
    if ((frame & 15) == 7) memcpy(CHR + 89 * 8, (frame & 16) ? litA : CHR + 90 * 8, 8);
    if (phase == 2 ? !(frame & 1) : !(frame & 3)) snow_step(phase == 2 || (frame & 4));
    if (phase == 1) {
        /* päivän lastit järjestyksessä: lapio, piikit, puuseinät, valot */
        static u16 el;
        el = DAY_T[crew] - day_t;
        for (k = 1; k < 5; ++k) if (el == SLCALL[crew][k]) sleigh_call(k);
        --day_t;
        if ((day_t % 50) == 0) hud_dirty |= H_PHASE;
        if (day_t == 0) start_night();
    } else if (phase == 2 && tick) {
        if (to_spawn) {
            if (--spawn_t == 0) {
                spawn_t = spawn_int + (rnd() & (team ? 7 : 15));
                zspawn();
                if (night >= dif[team][D_PAIR] && (rnd() & 1) && to_spawn) zspawn();
            }
        } else if (nz == 0 && !bt) start_day();
        if ((frame & 127) == 0 && nz) sfx(2, 0x10, 0x0a, 0x03 + (rnd() & 1), -0, 20, 0);
    }
    if (shake) { --shake; fscroll = 0x18 | (rnd() & 3); } else fscroll = 0x18;
    if (flash_t) {
        --flash_t;
        fieldbg = flash_t ? (ex_t ? 1 : 2) : basebg;
    }
    if (msg_t && --msg_t == 0) { hud_static(); }
    hud_update();
    if (phase < 3) {
        if (pl.on == ALIVE && !pl.php) fall_player();
        for (k = 1; k < 4; ++k) {
            if (PP[k]->on != ALIVE || PP[k]->php) continue;
            SWAP(k);
            fall_player();
            SWAP(k);
        }
        if (!nalive) {
            bt_end();
            phase = 3;
            pdead_t = 150;
            nightsurv = night ? night - 1 : 0;
            msg(TR("pukit kaatuivat!", "yes. we are dead. what can i say"), 2, 150);
            music_start(M_DEATH);
        }
    }
    POKE(0xD010, msbx);
}

#ifndef BOT /* KERNALin alle (c64.cfg): bottikäännöksessä siellä on botti */
#pragma code-name(push, "HI")
#endif
/* ---------------- otsikko ---------------- */
#ifndef BOT /* tilaa botille: ei logoa eikä ohjetekstejä */
/* isossa logossa Ä:n pisteet irti kirjaimesta */
static const u8 BIGAE[8] = {0x66, 0x00, 0x3C, 0x66, 0x7E, 0x66, 0x66, 0x00};
static void big_text(u8 x0, u8 y0, const char *s, u8 c1, u8 c2) {
    static u8 ch, r, cx, cy, q, *g, b0, b1;
    while ((ch = *s++)) {
        if (ch >= 0x40 && ch < 0x60) ch -= 0x40;
        g = ch == 27 ? (u8 *)BIGAE : CHR + ch * 8;
        for (cy = 0; cy < 4; ++cy) {
            b0 = g[cy * 2];
            b1 = g[cy * 2 + 1];
            for (cx = 0; cx < 4; ++cx) {
                r = 6 - cx * 2;
                q = ((b0 >> (r + 1)) & 1) | (((b0 >> r) & 1) << 1) | (((b1 >> (r + 1)) & 1) << 2) | (((b1 >> r) & 1) << 3);
                SCR[ROW[y0 + cy] + x0 + cx] = 144 + q;
                COLR[ROW[y0 + cy] + x0 + cx] = cy < 2 ? c1 : c2;
            }
        }
        x0 += 4;
    }
}
#endif
static void title(void) {
    static u8 i, t;
    for (i = 0; i < 4; ++i) PP[i]->on = OFF;
    POKE(0xD015, 0);
    music_start(M_TITLE);
    fieldbg = 0;
    hudbg = 0;
    bordcol = 0;
    fscroll = 0x18;
    for (i = 0; i < 25; ++i) clr_row(i, 1);
#ifndef BOT
    big_text(10, 1, "tappo", 1, 2);
    big_text(10, 6, "joulu", 5, 2);
    puts_at(3, 11, TR("p[iv[ll[ rakenna: hae pukin reest[", "in day you build. santa bring things,"), 1);
    puts_at(3, 12, TR("yksi tavara kerrallaan. tuli asettaa", "you take one and with fire you put."), 1);
    puts_at(3, 13, TR("sen eteesi. valot kuuseen: pum!", "if lights is in spruce, it explode."), 1);
    puts_at(3, 15, TR("y]ll[ ammu: krampukset kulkevat", "in night you shoot. krampus come same"), 1);
    puts_at(3, 16, TR("aamun reitti[. tuli ampuu.", "way what was in morning, for sure."), 1);
    puts_at(3, 17, TR("pukin lahjoissa on pyssyj[.", "inside present is gun. quite good."), 1);
    puts_at(3, 18, TR("ohjain 2: vihre[", "joystick 2: green"), 5);
    puts_at(3, 19, TR("ohjain 1: sininen", "joystick 1: blue"), 6);
    puts_at(22, 18, TR("sovitin: oranssi", "adapter: orange"), 7);
    puts_at(22, 19, TR("ja violetti", "and purple"), 4);
    if (hiscore) {
        puts_at(12, 21, TR("enn[tys", "record "), 5);
        pnum(20, 21, hiscore, 5, 5);
    } else puts_at(4, 21, TR("t[n[ jouluna kaikki ovat tuhmia.", "this year all people is naughty."), 2);
#endif
    /* lumisade otsikon taustalle */
    {
        static u16 c;
        static u8 r;
        for (c = 0; c < 1000; ++c) {
            r = (u8)(c / 40);
            if (SCR[c] == 32 && (r < 11 || r == 14 || r == 20 || r == 22 || r == 24)) {
                SCR[c] = 64 + rnd() % 3;
                COLR[c] = 8 + 1;
            }
        }
    }
    t = 0;
    for (;;) {
        while (!frame_flag) ;
        frame_flag = 0;
        if (!++t) t = 64;
        ++seed;
        if (!(t & 1)) snow_step(t & 2);
        puts_at(13, 23, (t & 32) ? TR("paina tulta  ", "push fire    ") : "             ", 7);
        read_sticks();
        if (t > 20 && fire_joins()) break;
        sfx_update();
    }
    seed ^= (u16)PEEK(0xD012) << 8 | t;
    if (dbg_seed) seed = dbg_seed; /* testeille toistettava kenttä */
    if (!seed) seed = 1;
}

#ifndef BOT
#pragma code-name(pop)
#endif
/* ---------------- alustus ---------------- */
extern u8 _HI_RUN__[], _HI_LOAD__[], _HI_SIZE__[];
static void sys_init(void) {
    static u16 i;
    static const u8 *p;
    static u8 code, old;
    POKE(0xD011, 0x0B); /* muuttujat ovat vielä näkyvässä ruutumuistissa: kuva pois irq_initiin asti */
    for (i = 0; i < 25; ++i) ROW[i] = i * 40;
    __asm__("sei");
    old = PEEK(1);
    POKE(1, (old & 0xF8) | 2); /* merkki-ROM näkyviin $D000:aan */
    for (i = 0; i < 512; ++i) CHR[i] = PEEK(0xD000 + i);
    POKE(1, old);
    __asm__("cli");
    memset(CHR + 512, 0, 2048 - 512);
    p = gfx_chars;
    while ((code = *p++) != 255) {
        memcpy(CHR + code * 8, p, 8);
        p += 8;
    }
    memcpy(SPRM, gfx_sprites, gfx_nsprites * 64);
    memcpy(_HI_RUN__, _HI_LOAD__, (u16)_HI_SIZE__); /* soitin tai botti KERNALin alle */
    /* luotirata katsoo reunalla rivin verran taulukon ohi: occ:n ja sitä edeltävän fl:n loppu tyhjiksi */
    memset(occ + NC, 0, 104);
    memset(fl + NC, 0, 104);
    memcpy(waterA, CHR + 75 * 8, 8);
    memcpy(litA, CHR + 89 * 8, 8);
    POKE(0xDD00, (PEEK(0xDD00) & 0xFC) | 0); /* VIC-pankki 3 */
    POKE(0xD018, 0x02);
    /* CIA1-portit tuloiksi: näppäimistön sarakkeita ei ajeta, joten ohjaimet lukevat puhtaasti */
    POKE(0xDC02, 0);
    POKE(0xDC03, 0);
    POKE(0xDD03, 0x80); /* käyttäjäportti: vain sovittimen valintalinja PB7 ulos */
    POKE(0xD022, 2);
    POKE(0xD023, 11);
    POKE(0xD025, 1); /* parrat ja turkikset */
    POKE(0xD026, 2);
    POKE(0xD01C, MCOL);
    POKE(0xD01B, 0);
    POKE(0xD418, 0x0F);
    irq_init();
}

static u8 flow_starved;
/* päivällä lasketaan vain aamun reitti kentän keskelle, yöllä etäisyys lähimpään tonttuun */
static void flow_step(u8 budget) {
    static u8 k;
    static u16 a;
    if (flow_busy) {
        if (flow_run(budget)) {
            dbg_flowf = dbg_frames - dbg_flow0;
            dbg_pops = flow_pops;
            ++dbg_flown;
            if (flow_ovf) { ++dbg_ovfc; if (flow_isroute) route_dirty = 1; else flow_dirty = 1; }
            if (flow_isroute) route_make();
        }
        return;
    }
    flow_isroute = route_dirty;
    if (route_dirty) {
        route_dirty = 0;
        flow_sl[0] = (u8)PSTART;
        flow_sh[0] = PSTART >> 8;
        flow_n = 1;
    } else {
        flow_dirty = 0;
        if (phase == 1) return;
        flow_n = 0;
        for (k = 0; k < 4; ++k) {
            if (!pal[k]) continue;
            a = PP[k]->pc;
            flow_sl[flow_n] = (u8)a;
            flow_sh[flow_n] = a >> 8;
            ++flow_n;
        }
        if (!flow_n) return;
    }
    dbg_flow0 = dbg_frames;
    flow_start();
}
void stack_init(void);
int main(void) {
    static u8 again;
    stack_init();
    sys_init();
    again = 0;
    for (;;) {
        if (!again) title();
        again = 0;
        game_init();
        for (;;) {
            while (!frame_flag) {
                if (flow_busy || ((flow_dirty || route_dirty) && phase < 3)) {
                    flow_step(4);
                    flow_starved = 0;
                }
            }
            frame_flag = 0;
            /* reittilaskenta saa osuutensa myös silloin, kun ruutuaikaa ei jää yli */
            if (flow_starved && phase < 3 && (flow_busy || flow_dirty || route_dirty)) flow_step(8);
            flow_starved = 1;
            game_update();
            if (frame_flag) ++dbg_over;

            if (phase == 3 && --pdead_t == 0) {
                phase = 4;
                if (kills > hiscore) hiscore = kills;
                day_t = 40 * 50;
            } else if (phase == 4) {
                /* tuli: uusi peli samoilla pelaajilla (ja niillä, jotka painoivat) */
                if (fire_joins()) { again = 1; break; }
                if (!(--day_t & 127)) {
                    if (day_t & 128) msg(TR("tuli: uusi peli", "if you push fire, we go again"), 7, 127);
                    else {
                        msg(TR("y]t     tapot       enn[tys      ", "night    kills       record         "), 1, 127);
                        pnum(8, 1, nightsurv, 2, 1);
                        pnum(17, 1, kills, 5, 1);
                        pnum(31, 1, hiscore, 5, 1);
                    }
                }
                if (!day_t) break; /* otsikkoon */
            }
        }
    }
    return 0;
}
