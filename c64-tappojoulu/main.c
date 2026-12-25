/* TAPPOKÄYTÄVÄ – Commodore 64 -versio (cc65) */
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
#define T_SPIKE 2
#define T_WATER 3
#define T_SPAWN 4
#define T_RUBBLE 5
#define T_ROCK 16
#define T_TREE 17
#define T_SAND 18
#define T_STONE 19
#define T_BARREL 20
#define T_BEDROCK 21

#define FL_BLOOD 1
#define FL_GREN 2
#define FL_MED 4
#define FL_PATH 8
#define FL_X 16
#define FL_NEW 32
#define FL_PBOX 64
#define FL_KEEP (FL_BLOOD | FL_PBOX)

/* sivurajoille kohdistetut taulukot vapaassa muistissa (ohjelma < $9800, pino $B800-$BFFF) */
#define map ((u8 *)0x9800)
#define hp ((u8 *)0x9C00)
#define fl ((u8 *)0xA000)
#define occ ((u8 *)0xA400)
#define tv ((u8 *)0xA800)

extern volatile u8 frame_flag;
extern u8 *flow_cur;
extern u8 flow_busy;
extern u16 flow_pops;
extern u8 flow_ovf;
void __fastcall__ music_start(u8 song);
void __fastcall__ snow_step(u8 wind);
extern u8 music_speed;
#define M_TITLE 0
#define M_DAY 1
#define M_NIGHT 2
#define M_DAWN 3
#define M_DEATH 4
u16 dbg_pops, dbg_ovfc, dbg_flown;
extern u8 fieldbg, hudbg, fscroll, bordcol;
extern u16 seed;
void irq_init(void);
void flow_reset(void);
void __fastcall__ flow_start(u16 c);
u8 __fastcall__ flow_run(u8 budget);
u8 rnd(void);
extern const u8 gfx_chars[];
extern const u8 gfx_sprites[];
extern const u8 gfx_nsprites;

/* testiohjaus monitorista: dbg_mode=1 -> ohjain = dbg_joy, näppäin = dbg_key */
u8 dbg_mode, dbg_joy, dbg_key, dbg_prof, dbg_cmd;
u16 dbg_frames, dbg_over, dbg_maxl, dbg_l0, dbg_steps, dbg_draws, dbg_flowf, dbg_flow0;
#ifdef PROF
u16 dbg_sec[12];
u8 dbg_ring[128];
u8 dbg_rp;
static u16 prof_s0;
static u8 prof_st0;

static u16 prof_last;
static u16 rline(void) {
    static u8 a, b, h;
    do { a = PEEK(0xD012); h = PEEK(0xD011); b = PEEK(0xD012); } while (a != b);
    return a | ((h & 0x80) << 1);
}
static void PT(u8 n) {
    static u16 t, d;
    t = rline();
    d = t >= prof_last ? t - prof_last : t + 312 - prof_last;
    dbg_sec[n] += d;
    prof_last = rline();
}
#define PT0() prof_last = rline()
#else
#define PT(n)
#define PT0()
#endif

u16 ROW[25];
static const s16 NOFF[4] = {-40, 40, -1, 1};
static const s8 DX[8] = {1, 1, 0, -1, -1, -1, 0, 1};
static const s8 DY[8] = {0, 1, 1, 1, 0, -1, -1, -1};
static const s16 DOFF[8] = {1, 41, 40, 39, -1, -41, -40, -39};
static const u8 TRCH[8] = {96, 99, 97, 98, 96, 99, 97, 98};
static const u8 JDIR[16] = {255, 6, 2, 255, 4, 5, 3, 255, 0, 7, 1, 255, 255, 255, 255, 255};
static const u8 BIT[8] = {1, 2, 4, 8, 16, 32, 64, 128};
static const u8 TMAX[22] = {0, 0, 10, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 120, 60, 60, 150, 20, 255};

/* ---------------- tila ---------------- */
static u8 phase; /* 0 otsikko 1 päivä 2 yö 3 kuollut */
u16 frame;
u8 night, nightsurv;
u16 kills, score, hiscore;
u8 kdig[5];
u16 day_t;
u8 to_spawn, spawn_t, spawn_int, nspw;
u16 SPC[4];
u8 spord[4];

u16 px, py, pc;
u8 pdir, panim, pmoving, pinv, php, pdead_t;
#ifdef BOT
u16 dbg_dmg[5];
#endif
u8 mode, item, maa, kivi, gren;
u8 heat, overheat, fire_cd, act_cd;
u8 rage, rage_t;
u8 joy, ojoy;
u16 pbox[4];
u8 flow_dirty, preview_dirty;
u8 shake, flash_t, msg_t;
u8 hud_dirty;
u8 grasscol;
u8 basebg;
u8 msbx;
u8 fade_t, fade_dir;
u8 tcell_ok;
u16 tcell;
u8 waterA[8];

/* zombit */
#define MAXZ 40
u8 zt[MAXZ], zh[MAXZ], ztm[MAXZ], zch[MAXZ], zfr[MAXZ], zfc[MAXZ];
u16 zc[MAXZ];
u8 zx[MAXZ], zy[MAXZ];
u8 nz;
u8 zlist[MAXZ];
extern u8 zready[MAXZ], nready, zs_k, zs_cd;
extern u16 zs_c, zs_bn;
u8 zdec(void);
u8 zscan(void);
static const u8 ZSTEP[4] = {15, 8, 19, 21};
static const u8 ZHP[4] = {5, 3, 14, 6};
static const u8 ZSTAG[4] = {6, 4, 3, 7};
static const u8 ZCOL[4] = {8 + 4, 8 + 5, 8 + 3, 8 + 1};
static const u8 ZDMG[4] = {5, 4, 9, 5};
static const u8 ZWALL[4] = {5, 4, 14, 5};

/* väliaikaiset merkit (jäljet, välähdykset) */
#define NTMP 32
u16 tmpa[NTMP], tmpb[NTMP];
u8 ntmpa, ntmpb, tcur;

/* sisälmykset: spritet 2-6 */
#define NG 5
extern u8 gxl[NG], gxh[NG], gyl[NG], gyh[NG], gzl[NG], gzh[NG];
extern u8 gvxl[NG], gvxh[NG], gvyl[NG], gvyh[NG], gvzl[NG], gvzh[NG], glife[NG];
u8 gib_phys(void);
u8 gnext;

/* kranaatti / räjähdys (sprite 1) */
u8 gr_on, gr_fuse, gr_dir, gr_fly, ex_t;
u16 grx, gry;
#define NEXQ 12
u16 exq_c[NEXQ];
u8 exq_t[NEXQ], exq_r[NEXQ], nexq;

/* reittiesikatselu */
#define NPATH 200
u16 pathc[NPATH];
u16 npath;

/* ääni */
u8 sf[3], slen[3], sw[3], spri[3];
s8 sd[3];

/* ---------------- apurutiinit ---------------- */
static const u8 VB[3] = {0, 7, 14};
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
    static u8 v;
    static u8 *p;
    v = 0;
    if (slen[v]) {
        p = (u8 *)0xD400 + VB[v];
        if (slen[v] == 1) { p[4] = sw[v]; slen[v] = 0; }
        else { --slen[v]; sf[v] += sd[v]; p[1] = sf[v]; }
    }
}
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
#define S_RAGE() sfx(2, 0x20, 0x09, 0x08, 3, 30, 8)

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
static const u8 TCH[22] = {64, 70, 73, 75, 77, 94, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 80, 83, 86, 89, 92, 78};
static const u8 TCL[22] = {9, 8, 9, 11, 8, 9, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 9, 13, 9, 9, 15, 8};
u16 dc;
static void drawc(void) {
    static u8 t, f, o, ch, cl;
    ++dbg_draws;
    o = occ[dc];
    if (o) {
        --o;
        ch = zch[o];
        cl = ZCOL[zt[o]];
    } else {
        t = map[dc];
        f = fl[dc];
        ch = TCH[t];
        cl = TCL[t];
        if (t == T_GRASS) {
            cl = grasscol;
            if (f & (FL_GREN | FL_MED | FL_PATH | FL_BLOOD)) {
                if (f & FL_GREN) { ch = 136; cl = 8 + 7; }
                else if (f & FL_MED) { ch = 137; cl = 8 + 1; }
                else if (f & FL_PATH) { ch = 69; cl = 8 + 2; }
                else ch = 67 + (tv[dc] & 1);
            } else ch += tv[dc];
        } else if (t < 16) {
            if (t == T_PIT) {
                if (f & FL_PATH) ch = 72;
                else if (f & FL_BLOOD) ch = 71;
            } else if ((f & FL_BLOOD) && (t == T_SPIKE || t == T_RUBBLE)) ++ch;
        } else if (f & FL_X) {
            ch = 79; cl = 8 + 2;
        } else if (t != T_BEDROCK) {
            if (t != T_BARREL && (f & FL_BLOOD)) ch += 2;
            else if (hp[dc] < (TMAX[t] >> 1)) ++ch;
        }
    }
    FS[dc] = ch;
    FC[dc] = cl;
}
#define draw(c) do { dc = (c); drawc(); } while (0)
static void draw_all(void) {
    for (dc = 0; dc < NC; ++dc) drawc();
}

/* väliaikaiset merkit näkyvät kaksi ruutua: kaksi vuorottelevaa puskuria */
static void tmp_add(u16 c, u8 ch, u8 col, u8 ttl) {
    (void)ttl;
    FS[c] = ch;
    FC[c] = col;
    if (tcur) { if (ntmpb < NTMP) tmpb[ntmpb++] = c; }
    else { if (ntmpa < NTMP) tmpa[ntmpa++] = c; }
}
static void tmp_update(void) {
    static u8 k;
    tcur ^= 1;
    if (tcur) { for (k = 0; k < ntmpb; ++k) draw(tmpb[k]); ntmpb = 0; }
    else { for (k = 0; k < ntmpa; ++k) draw(tmpa[k]); ntmpa = 0; }
}
static void blood(u16 c) {
    if (map[c] != T_WATER && map[c] != T_BEDROCK && map[c] != T_SPAWN) {
        fl[c] |= FL_BLOOD;
        if (!occ[c]) draw(c);
    }
}

/* ---------------- sisälmykset ---------------- */
static void gib(u16 x, u16 y, u8 col, u8 kind) {
    static u8 i;
    static u16 v;
    i = gnext;
    if (++gnext == NG) gnext = 0;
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
    SPTR[2 + i] = kind;
    SPCOL(2 + i) = col;
    spr_on(2 + i);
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
#define H_RAGE 4
#define H_PHASE 8
#define H_MODE 16
#define H_RES 32
#define H_KILLS 64
static const char *const MODEN[3] = {"ase    ", "kaiva  ", "rakenna"};
static const char *const ITEMN[4] = {"1valli ", "2muuri ", "3piikit", "4lahja "};
static const u8 MODEC[3] = {7, 3, 5};

static void hud_static(void) {
    clr_row(0, 1);
    clr_row(1, 1);
    puts_at(0, 0, "hp", 1);
    puts_at(11, 0, "l[mp]", 15 & 7);
    puts_at(22, 0, "raivo", 4);
    puts_at(18, 1, "l", 9 & 7);
    puts_at(23, 1, "k", 1);
    puts_at(28, 1, "kr", 7);
    hud_dirty = 255;
}
static void hud_update(void) {
    if (hud_dirty & H_HP) bar(2, 0, (u8)((php * 8) / 25), 8, php > 30 ? 5 : 2);
    if (hud_dirty & H_HEAT) bar(16, 0, (u8)(heat / 5), 5, overheat ? 2 : 7);
    if (hud_dirty & H_RAGE) bar(27, 0, rage_t ? (u8)(rage_t / 20) : (u8)(rage / 5), 5, rage >= 100 || rage_t ? ((frame & 8) ? 2 : 4) : 4);
    if (hud_dirty & H_PHASE) {
        if (phase == 2) {
            puts_at(33, 0, "y]", 3);
            puts_at(35, 0, "   ", 3);
            pnum(36, 0, night, 2, 3);
            puts_at(38, 0, " ", 3);
        } else {
            puts_at(33, 0, "pv", 7);
            pnum(36, 0, day_t / 50, 2, 7);
            puts_at(35, 0, " ", 7);
            puts_at(38, 0, "s", 7);
        }
    }
    if (msg_t) { hud_dirty &= H_MODE | H_RES | H_KILLS; return; }
    if (hud_dirty & H_MODE) {
        puts_at(0, 1, MODEN[mode], MODEC[mode]);
        puts_at(8, 1, ITEMN[item], mode == 2 ? 1 : 3);
    }
    if (hud_dirty & H_RES) {
        pnum(19, 1, maa, 2, 1);
        pnum(24, 1, kivi, 2, 1);
        pnum(30, 1, gren, 1, 1);
    }
    if (hud_dirty & H_KILLS) {
        static u8 q;
        for (q = 0; q < 5; ++q) { SCR[ROW[1] + 33 + q] = '0' + kdig[q]; COLR[ROW[1] + 33 + q] = 2; }
    }
    hud_dirty = 0;
}
static void msg(const char *s, u8 col, u8 t) {
    clr_row(1, col);
    puts_at((u8)(20 - (strlen(s) >> 1)), 1, s, col);
    msg_t = t;
}

/* ---------------- maailma ---------------- */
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
static void gen_world(void) {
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
    for (i = 0; i < 26; ++i) place_walk(T_TREE, 60, 1);
    for (i = 0; i < 3; ++i) place_walk(T_BARREL, 20, 1);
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
    for (i = 0; i < 2; ++i) {
        do {
            x = 4 + rnd() % 32;
            y = 3 + rnd() % 17;
            c = ROW[y] + x;
        } while (map[c] != T_GRASS || near_center(x, y));
        fl[c] |= FL_GREN;
    }
}

/* ---------------- räjähdykset ---------------- */
static void zkill(u8 i, u8 big);
static void destroy_cell(u16 c);

static void explode_q(u16 c, u8 r, u8 delay) {
    if (nexq >= NEXQ) return;
    exq_c[nexq] = c;
    exq_r[nexq] = r;
    exq_t[nexq] = delay;
    ++nexq;
}
static void do_explode(u16 c, u8 r, u8 own) {
    static s8 dx, dy;
    static u8 cx, cy, o, ad;
    static u16 n;
    static s16 ddx, ddy;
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
                if (zh[o] <= 10) zkill(o, 1);
                else zh[o] -= 10;
            }
            if (map[n] >= 16 && map[n] != T_BEDROCK) {
                if (map[n] == T_BARREL) {
                    hp[n] = 0;
                    destroy_cell(n);
                } else if (hp[n] > 70) {
                    hp[n] -= 70;
                    draw(n);
                } else destroy_cell(n);
            }
        }
    }
    /* pelaaja */
    ddx = (s16)(px >> 3) - cx;
    ddy = (s16)(py >> 3) - cy;
    if (ddx < 0) ddx = -ddx;
    if (ddy < 0) ddy = -ddy;
    if (!own && phase != 3 && ddx <= r && ddy <= r && !pinv) {
        ad = rage_t ? 12 : 25;
        php = php > ad ? php - ad : 0;
#ifdef BOT
        dbg_dmg[4] += ad;
#endif
        pinv = 20;
        hud_dirty |= H_HP;
        S_HURT();
    }
    /* räjähdyssprite */
    SPTR[1] = 141;
    SPCOL(1) = 7;
    POKE(0xD017, PEEK(0xD017) | 2);
    POKE(0xD01D, PEEK(0xD01D) | 2);
    spos(1, 24 + cx * 8 + 4 - 24, 67 + cy * 8 + 4 - 21);
    spr_on(1);
    ex_t = 16;
    gr_on = 0;
    shake = 14;
    flash_t = 3;
    S_BOOM();
}
static void destroy_cell(u16 c) {
    static u8 t;
    t = map[c];
    map[c] = T_RUBBLE;
    hp[c] = 0;
    fl[c] &= FL_KEEP;
    flow_dirty = 1;
    preview_dirty = 1;
    draw(c);
    gib(((c % 40) << 3) + 4, ((c / 40) << 3) + 4, 12, 140);
    if (t == T_BARREL) explode_q(c, 2, 6);
}
static void exq_update(void) {
    static u8 i;
    i = 0;
    while (i < nexq) {
        if (--exq_t[i] == 0) {
            do_explode(exq_c[i], exq_r[i], 0);
            --nexq;
            exq_c[i] = exq_c[nexq];
            exq_t[i] = exq_t[nexq];
            exq_r[i] = exq_r[nexq];
        } else ++i;
    }
    if (ex_t) {
        --ex_t;
        if (ex_t == 0) {
            spr_off(1);
            POKE(0xD017, PEEK(0xD017) & ~2);
            POKE(0xD01D, PEEK(0xD01D) & ~2);
        } else SPTR[1] = 141 + ((15 - ex_t) >> 2);
    }
}

/* ---------------- zombit ---------------- */
static void zset_ch(u8 i) {
    zch[i] = 104 + (zt[i] << 3) + ((zh[i] << 1) <= ZHP[zt[i]] ? 4 : 0) + (zfc[i] << 1) + zfr[i];
}
static void zkill(u8 i, u8 big) {
    static u16 c;
    static u8 t, k, x, y;
    c = zc[i];
    t = zt[i];
    occ[c] = 0;
    zt[i] = 255;
    for (k = 0; zlist[k] != i; ++k) ;
    zlist[k] = zlist[--nz];
    ++kills;
    for (k = 4; ; --k) { if (++kdig[k] < 10) break; kdig[k] = 0; if (!k) break; }
    rage = rage + (t == 2 ? 10 : 4) > 100 ? 100 : rage + (t == 2 ? 10 : 4);
    hud_dirty |= H_KILLS | H_RAGE;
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
    else if (map[c] == T_GRASS && !(fl[c] & (FL_GREN | FL_MED))) {
        k = rnd();
        if (k < 7) fl[c] |= FL_GREN;
        else if (k < 13) fl[c] |= FL_MED;
    }
    draw(c);
}
static void zhurt(u8 i, u8 dmg) {
    if (zh[i] <= dmg) { zkill(i, dmg > 1); return; }
    zh[i] -= dmg;
    if (ztm[i] < 40) ztm[i] += ZSTAG[zt[i]];
    fl[zc[i]] |= FL_BLOOD;
    zset_ch(i);
    tmp_add(zc[i], zch[i], 8 + 1, 2);
    S_HIT();
}
#define inpbox(n) (fl[n] & FL_PBOX)
static u8 ztype(void) {
    static u8 k, b;
    k = rnd() & 63;
    b = night < 3 ? 0 : night < 12 ? night + 2 : 14;
    if (k < b) return 2;
    if (night >= 2 && k < b + 8) return 3;
    if (night >= 2 && k < b + 8 + night * 3) return 1;
    return 0;
}
static void zspawn(u16 c, u8 t) {
    static u8 i;
    if (occ[c] || nz >= MAXZ || inpbox(c)) return;
    for (i = 0; i < MAXZ; ++i) if (zt[i] == 255) break;
    if (i == MAXZ) return;
    zt[i] = t;
    zh[i] = ZHP[t];
    zc[i] = c;
    zy[i] = (u8)(c / 40);
    zx[i] = (u8)(c - ROW[zy[i]]);
    ztm[i] = 10;
    zfr[i] = 0;
    zfc[i] = (c % 40) > 20 ? 1 : 0;
    zset_ch(i);
    occ[c] = i + 1;
    zlist[nz++] = i;
    --to_spawn;
    draw(c);
}
static void zstep(u8 i) {
    static u16 c, bn;
    static u8 d, t, tm, r;
    ++dbg_steps;
    c = zc[i];
    t = zt[i];
    tm = ZSTEP[t];
    if (rage_t) tm += tm >> 1;
    zs_c = c;
    zs_k = (u8)(frame + i) & 3;
    r = zscan();
    if (r == 0) {
        /* hyökkää pelaajaan */
        if (phase != 3 && !pinv) {
            d = ZDMG[t];
            if (rage_t) d >>= 1;
            php = php > d ? php - d : 0;
#ifdef BOT
            dbg_dmg[t] += d;
#endif
            pinv = 12;
            hud_dirty |= H_HP;
            blood(pc);
            flash_t = 2;
            S_HURT();
            if (shake < 4) shake = 4;
        }
        zfr[i] ^= 1;
        zset_ch(i);
        draw(c);
        ztm[i] = 30;
        return;
    }
    if (r == 4) {
        /* ei reittiä (muurattu sisään): suoraan pelaajaa kohti, seinät rikki */
        static s8 ddx, ddy;
        ddx = (s8)((u8)(px >> 3) - zx[i]);
        ddy = (s8)((u8)(py >> 3) - zy[i]);
        if ((ddx < 0 ? -ddx : ddx) >= (ddy < 0 ? -ddy : ddy)) bn = ddx < 0 ? c - 1 : c + 1;
        else bn = ddy < 0 ? c - 40 : c + 40;
        if (map[bn] == T_BEDROCK || occ[bn] || inpbox(bn)) { ztm[i] = tm; return; }
        r = map[bn] >= 16 ? 2 : 1;
    } else bn = zs_bn;
    if (r == 3) { ztm[i] = (tm >> 1) + (rnd() & 3); return; }
    if (r == 2) {
        /* hakkaa seinää */
        d = ZWALL[t];
        if (hp[bn] <= d) destroy_cell(bn);
        else { hp[bn] -= d; draw(bn); tmp_add(bn, FS[bn], 8 + 2, 2); }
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
    if (d == T_SPIKE) {
        fl[bn] |= FL_BLOOD;
        if (hp[bn] <= 1) { map[bn] = T_PIT; hp[bn] = 0; flow_dirty = 1; }
        else --hp[bn];
        zhurt(i, 2);
    }
}
static void zombies_update(void) {
    static u8 k, i, n;
    n = zdec();
    for (k = 0; k < n; ++k) {
        i = zready[k];
        if (zt[i] != 255) zstep(i);
    }
}

/* ---------------- reittiesikatselu (päivällä) ---------------- */
u16 newc[NPATH];
static void preview_clear(void) {
    static u16 k, c;
    for (k = 0; k < npath; ++k) {
        c = pathc[k];
        fl[c] &= ~(FL_PATH | FL_X);
        draw(c);
    }
    npath = 0;
}
static void preview_make(void) {
    static u8 s, step, k, bd, d, f;
    static u16 c, n, bn, nn, i;
    static u8 *fp;
    fp = flow_cur;
    nn = 0;
    for (s = 0; s < nspw; ++s) {
        c = SPC[spord[s]];
        for (step = 0; step < 90; ++step) {
            bd = fp[c];
            bn = c;
            for (k = 0; k < 4; ++k) {
                n = c + NOFF[k];
                d = fp[n];
                if (d < bd && map[n] != T_BEDROCK) { bd = d; bn = n; }
            }
            if (bn == c || bd == 0 || nn >= NPATH) break;
            c = bn;
            if (inpbox(c)) break;
            if (fl[c] & FL_NEW) continue;
            fl[c] |= FL_NEW;
            newc[nn++] = c;
        }
    }
    /* poista vanhat, joita ei enää ole */
    for (i = 0; i < npath; ++i) {
        c = pathc[i];
        if (!(fl[c] & FL_NEW)) { fl[c] &= ~(FL_PATH | FL_X); draw(c); }
    }
    /* lisää uudet */
    for (i = 0; i < nn; ++i) {
        c = newc[i];
        f = fl[c];
        d = map[c] >= 16 ? FL_X : FL_PATH;
        fl[c] = (f & ~(FL_NEW | FL_PATH | FL_X)) | d;
        if ((f & (FL_PATH | FL_X)) != d) draw(c);
        pathc[i] = c;
    }
    npath = nn;
}

/* ---------------- toiminnot ---------------- */
static void fire_gun(void) {
    static u16 c;
    static u8 s, pierce, t, x, y, o, dmg;
    c = pc;
    x = (u8)(px >> 3);
    y = (u8)(py >> 3);
    pierce = 0;
    dmg = rage_t ? 2 : 1;
    for (s = 0; s < 14; ++s) {
        x += DX[pdir];
        y += DY[pdir];
        if (x < 1 || x > 38 || y < 1 || y > 21) break;
        c += DOFF[pdir];
        o = occ[c];
        if (o) {
            zhurt(o - 1, dmg);
            if (++pierce >= 3) break;
            continue;
        }
        t = map[c];
        if (t >= 16) {
            if (t == T_BARREL) { hp[c] = 0; destroy_cell(c); }
            else tmp_add(c, 140, 8 + 7, 2);
            break;
        }
        tmp_add(c, TRCH[pdir], 7, 2);
    }
    S_SHOT();
    SPCOL(0) = 7;
    fire_cd = rage_t ? 3 : 7;
    if (!rage_t) {
        heat += 14;
        if (heat >= 100) { heat = 100; overheat = 1; S_HOT(); msg("ase ylikuumeni!", 2, 50); }
    }
    hud_dirty |= H_HEAT;
}
static u8 can_build(u16 c) {
    static u8 t;
    t = map[c];
    if (occ[c] || inpbox(c)) return 0;
    if (item == 2) return t == T_PIT && kivi >= 1;
    if (t != T_GRASS && t != T_RUBBLE) return 0;
    if (fl[c] & (FL_GREN | FL_MED)) return 0;
    if (item == 0) return maa >= 1;
    if (item == 1) return kivi >= 2;
    return kivi >= 2 && maa >= 1;
}
static u8 can_dig(u16 c) {
    static u8 t;
    t = map[c];
    if (occ[c] || t == T_BEDROCK || t == T_SPAWN || t == T_PIT || t == T_WATER) return 0;
    return 1;
}
static void do_build(u16 c) {
    if (!can_build(c)) { S_DENY(); return; }
    fl[c] &= FL_KEEP;
    switch (item) {
    case 0: map[c] = T_SAND; hp[c] = 60; --maa; break;
    case 1: map[c] = T_STONE; hp[c] = 150; kivi -= 2; break;
    case 2: map[c] = T_SPIKE; hp[c] = 10; --kivi; break;
    default: map[c] = T_BARREL; hp[c] = 20; kivi -= 2; --maa;
    }
    flow_dirty = 1;
    preview_dirty = 1;
    hud_dirty |= H_RES;
    draw(c);
    S_BUILD();
}
static void do_dig(u16 c) {
    static u8 t;
    if (!can_dig(c)) { S_DENY(); return; }
    t = map[c];
    if (t >= 16) {
        if (t == T_BARREL) { hp[c] = 0; destroy_cell(c); return; }
        tmp_add(c, 140, 8 + 1, 2);
        if (hp[c] > 30) { hp[c] -= 30; draw(c); S_DIG(); return; }
        if (t == T_ROCK) kivi += 2;
        else if (t == T_STONE) kivi += 1;
        else maa += (t == T_TREE) ? 2 : 1;
        map[c] = T_GRASS;
        hp[c] = 0;
        fl[c] &= FL_KEEP;
    } else if (t == T_SPIKE) {
        map[c] = T_PIT;
        ++kivi;
    } else {
        map[c] = T_PIT;
        fl[c] &= FL_KEEP;
        ++maa;
    }
    if (maa > 99) maa = 99;
    if (kivi > 99) kivi = 99;
    flow_dirty = 1;
    preview_dirty = 1;
    hud_dirty |= H_RES;
    draw(c);
    S_DIG();
}
static void throw_grenade(void) {
    if (!gren || gr_on || ex_t) { S_DENY(); return; }
    --gren;
    hud_dirty |= H_RES;
    gr_on = 1;
    gr_fuse = 45;
    gr_fly = 22;
    gr_dir = pdir;
    grx = px;
    gry = py;
    SPTR[1] = 140;
    SPCOL(1) = 7;
    spr_on(1);
    S_BUILD();
}
static void grenade_update(void) {
    static u16 nx, ny, c;
    if (!gr_on) return;
    if (gr_fly) {
        --gr_fly;
        nx = grx + DX[gr_dir] * 3;
        ny = gry + DY[gr_dir] * 3;
        c = ROW[ny >> 3] + (nx >> 3);
        if (nx < 8 || nx > 311 || ny < 8 || ny > 175 || map[c] >= 16 || occ[c]) gr_fly = 0;
        else { grx = nx; gry = ny; }
    }
    spos(1, 24 + grx - 4, (u8)(67 + gry - 4 - (gr_fly ? (u8)((gr_fly * (22 - gr_fly)) >> 3) : 0)));
    if (--gr_fuse == 0) {
        gr_on = 0;
        do_explode(ROW[gry >> 3] + (grx >> 3), 2, 1);
    }
}

/* ---------------- pelaaja ---------------- */
u16 bx, by;
static u8 boxfree(void) {
    static u8 x0, x1, y0, y1;
    static u8 *mp, *op;
    x0 = (u8)((bx - 3) >> 3);
    x1 = (u8)((bx + 2) >> 3);
    y0 = (u8)((by - 3) >> 3);
    y1 = (u8)((by + 2) >> 3);
    mp = map + ROW[y0];
    op = occ + ROW[y0];
    if (mp[x0] >= 16 || op[x0] || mp[x1] >= 16 || op[x1]) return 0;
    if (y1 != y0) {
        mp = map + ROW[y1];
        op = occ + ROW[y1];
        if (mp[x0] >= 16 || op[x0] || mp[x1] >= 16 || op[x1]) return 0;
    }
    return 1;
}
#define BOXFREE(X, Y) (bx = (X), by = (Y), boxfree())
static u16 opx = 0xffff, opy;
static void calc_pbox(void) {
    static u8 x0, x1, y0, y1;
    if (px == opx && py == opy) return;
    opx = px;
    opy = py;
    fl[pbox[0]] &= ~FL_PBOX;
    fl[pbox[1]] &= ~FL_PBOX;
    fl[pbox[2]] &= ~FL_PBOX;
    fl[pbox[3]] &= ~FL_PBOX;
    x0 = (u8)((px - 3) >> 3);
    x1 = (u8)((px + 2) >> 3);
    y0 = (u8)((py - 3) >> 3);
    y1 = (u8)((py + 2) >> 3);
    pbox[0] = ROW[y0] + x0;
    pbox[1] = ROW[y0] + x1;
    pbox[2] = ROW[y1] + x0;
    pbox[3] = ROW[y1] + x1;
    fl[pbox[0]] |= FL_PBOX;
    fl[pbox[1]] |= FL_PBOX;
    fl[pbox[2]] |= FL_PBOX;
    fl[pbox[3]] |= FL_PBOX;
}
static void move_axis(s8 dx, s8 dy) {
    static u16 nx, ny;
    nx = px + dx;
    ny = py + dy;
    if (BOXFREE(nx, ny)) { px = nx; py = ny; return; }
    /* liu'uta kohti käytävää */
    if (dx) {
        if (BOXFREE(nx, py - 1) && BOXFREE(px, py - 1)) { --py; return; }
        if (BOXFREE(nx, py + 1) && BOXFREE(px, py + 1)) { ++py; return; }
        if (BOXFREE(nx, py - 2) && BOXFREE(px, py - 1)) { --py; return; }
        if (BOXFREE(nx, py + 2) && BOXFREE(px, py + 1)) { ++py; return; }
    } else {
        if (BOXFREE(px - 1, ny) && BOXFREE(px - 1, py)) { --px; return; }
        if (BOXFREE(px + 1, ny) && BOXFREE(px + 1, py)) { ++px; return; }
        if (BOXFREE(px - 2, ny) && BOXFREE(px - 1, py)) { --px; return; }
        if (BOXFREE(px + 2, ny) && BOXFREE(px + 1, py)) { ++px; return; }
    }
}
static void player_update(void) {
    static u8 d, steps, s, t, fire, fpress, spr;
    static s8 dx, dy;
    static u16 opc;
    fire = joy & 16;
    fpress = fire && !(ojoy & 16);
    d = JDIR[joy & 15];
    pmoving = d != 255;
    if (pmoving && !fire) pdir = d;
    if (pmoving) {
        dx = DX[d];
        dy = DY[d];
        t = map[pc];
        steps = 1 + ((frame & 3) == 0);
        if (t == T_WATER) steps = frame & 1;
        for (s = 0; s < steps; ++s) {
            if (dx) move_axis(dx, 0);
            if (dy) move_axis(0, dy);
        }
        if ((frame & 7) == 0) panim ^= 1;
    }
    opc = pc;
    pc = ROW[py >> 3] + (px >> 3);
    calc_pbox();
    if (pc != opc) {
        flow_dirty = 1;
        if (fl[pc] & FL_GREN) { fl[pc] &= ~FL_GREN; gren = gren + 2 > 9 ? 9 : gren + 2; hud_dirty |= H_RES; draw(pc); S_PICK(); msg("+2 joulupalloa", 7, 40); }
        if (fl[pc] & FL_MED) { fl[pc] &= ~FL_MED; php = php + 30 > 100 ? 100 : php + 30; hud_dirty |= H_HP; draw(pc); S_PICK(); msg("karkkikeppi +30hp", 5, 40); }
    }
    /* toiminnot */
    if (fire_cd) --fire_cd;
    if (act_cd) --act_cd;
    tcell = pc + DOFF[pdir];
    if (mode == 0) {
        if (fire && !fire_cd && !overheat) fire_gun();
    } else if (mode == 1) {
        tcell_ok = can_dig(tcell);
        if (fire && !act_cd) { do_dig(tcell); act_cd = 10; }
    } else {
        tcell_ok = can_build(tcell);
        if (fire && !act_cd) { do_build(tcell); act_cd = fpress ? 12 : 18; }
    }
    if (!fire_cd || fire_cd < 5) SPCOL(0) = pinv & 2 ? 2 : 1;
    /* jäähdytys */
    if (heat) {
        --heat;
        if (heat && !overheat && !(fire && mode == 0)) --heat;
        if (overheat && heat < 30) overheat = 0;
        if ((frame & 3) == 0) hud_dirty |= H_HEAT;
    }
    if (pinv) --pinv;
    /* sprite */
    if (pdir == 6) spr = 132;
    else if (pdir == 2) spr = 134;
    else if (pdir >= 3 && pdir <= 5) spr = 130;
    else spr = 128;
    SPTR[0] = spr + (pmoving ? panim : 0);
    spos(0, 24 + px - 6, (u8)(57 + py));
    /* kursori */
    if (mode && phase != 3) {
        spos(7, 24 + ((tcell % 40) << 3) - 1, (u8)(67 + ((tcell / 40) << 3) - 1));
        SPCOL(7) = tcell_ok ? 5 : 2;
        spr_on(7);
    } else spr_off(7);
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
static void start_night(void) {
    ++night;
    phase = 2;
    preview_clear();
    set_spawners(spawners_for(night));
    to_spawn = 8 + night * 6;
    if (to_spawn > 90) to_spawn = 90;
    spawn_int = night * 4 < 32 ? 44 - night * 4 : 12;
    spawn_t = 60;
    fade_t = 32;
    fade_dir = 1;
    hud_dirty = 255;
    music_start(M_NIGHT);
    if (night >= 5) music_speed = 3;
    msg("y] tulee - krampukset tulevat!", 2, 90);
}
static void start_day(void) {
    phase = 1;
    ++nightsurv;
    day_t = 40 * 50;
    php = php + 40 > 100 ? 100 : php + 40;
    gren = gren + 2 > 9 ? 9 : gren + 2;
    maa = maa + 5 > 99 ? 99 : maa + 5;
    kivi = kivi + 3 > 99 ? 99 : kivi + 3;
    set_spawners(spawners_for(night + 1));
    preview_dirty = 1;
    flow_dirty = 1;
    fade_t = 32;
    fade_dir = 0;
    hud_dirty = 255;
    music_start(M_DAWN);
    msg("aamu! +40hp +2kr +5l +3k", 7, 110);
}
static const u8 FADEN[4] = {15, 12, 11, 0};
static void recolor_grass(void) {
    static u16 c;
    static u8 *f, *m2;
    f = FC;
    m2 = map;
    for (c = 0; c < NC; ++c) {
        if (m2[c] == T_GRASS && !occ[c] && !(fl[c] & (FL_GREN | FL_MED | FL_PATH))) f[c] = grasscol;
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
    static u8 i;
    flow_reset();
    gen_world();
    for (i = 0; i < MAXZ; ++i) zt[i] = 255;
    nz = 0;
    night = 0;
    nightsurv = 0;
    kills = 0;
    memset(kdig, 0, 5);
    px = 20 * 8 + 4;
    py = 11 * 8 + 4;
    pc = ROW[11] + 20;
    opx = 0xffff;
    pbox[0] = pbox[1] = pbox[2] = pbox[3] = pc;
    calc_pbox();
    pdir = 0;
    php = 100;
    mode = 0;
    item = 0;
    maa = 8;
    kivi = 6;
    gren = 3;
    heat = 0;
    overheat = 0;
    rage = 0;
    rage_t = 0;
    fire_cd = act_cd = 0;
    pinv = 0;
    ntmpa = ntmpb = 0;
    nexq = 0;
    npath = 0;
    ex_t = 0;
    gr_on = 0;
    msg_t = 0;
    for (i = 0; i < NG; ++i) glife[i] = 0;
    POKE(0xD015, 0);
    POKE(0xD017, 0);
    POKE(0xD01D, 0);
    SPTR[0] = 128;
    SPCOL(0) = 1;
    SPTR[7] = 145;
    spr_on(0);
    phase = 1;
    day_t = 60 * 50;
    set_spawners(1);
    fieldbg = basebg = 15;
    grasscol = 8 + 1;
    bordcol = 12;
    hudbg = 0;
    fade_t = 0;
    draw_all();
    hud_static();
    flow_dirty = 1;
    preview_dirty = 1;
    music_start(M_DAY);
    msg("p[iv[: kaiva ja rakenna. space=tila", 1, 150);
}

#ifdef BOT
static const u8 DIR3[9] = {5, 6, 7, 4, 255, 0, 3, 2, 1};
u8 bot_near, bot_gren, bot_rage, bot_wait, bot_ldir = 255, bot_noauto;
static u8 bot(void) {
    static u8 i, bd, d, ax, ay, al, best, bdir, pxc, pyc, k;
    static s8 dx, dy;
    k = 0;
    pxc = (u8)(px >> 3);
    pyc = (u8)(py >> 3);
    bd = 255;
    bot_near = 0;
    best = 255;
    for (i = 0; i < MAXZ; ++i) {
        if (zt[i] == 255) continue;
        dx = (s8)(zx[i] - pxc);
        dy = (s8)(zy[i] - pyc);
        ax = dx < 0 ? -dx : dx;
        ay = dy < 0 ? -dy : dy;
        d = ax > ay ? ax : ay;
        if (d <= 3) ++bot_near;
        al = (dx == 0 || dy == 0 || ax == ay);
        if (!al) continue;
        if (d < bd) {
            /* tulilinja vapaa? */
            {
                static u16 c;
                static u8 s2, dd;
                dd = DIR3[(dy < 0 ? 0 : dy > 0 ? 6 : 3) + (dx < 0 ? 0 : dx > 0 ? 2 : 1)];
                c = pc;
                for (s2 = 1; s2 < d; ++s2) {
                    c += DOFF[dd];
                    if (map[c] >= 16) break;
                }
                if (s2 < d) continue;
            }
            bd = d;
            best = i;
            bdir = DIR3[(dy < 0 ? 0 : dy > 0 ? 6 : 3) + (dx < 0 ? 0 : dx > 0 ? 2 : 1)];
        }
    }
    joy = 0;
    mode = 0;
    if (best != 255) {
        if (bdir != bot_ldir) { bot_ldir = bdir; bot_wait = 8; }
        pdir = bdir;
        if (bot_wait) --bot_wait; else if (bd <= 14) joy = 16;
    }
    if (bot_near >= 4 && gren && !gr_on && !ex_t && best != 255 && bd >= 3) { k = 'g'; ++bot_gren; }
    if (rage >= 100 && bot_near >= 2) { k = 'r'; ++bot_rage; }
    if (phase == 1 && !bot_noauto) k = 'n';
    return k;
}
#endif
static void read_input(void) {
    static u8 k;
    ojoy = joy;
#ifdef BOT
    if (dbg_mode == 2) {
        k = bot();
        goto keys;
    }
#endif
    if (dbg_mode) joy = dbg_joy;
    else joy = (~PEEK(0xDC00)) & 0x1F;
    k = cbm_k_getin();
    if (dbg_key) { k = dbg_key; dbg_key = 0; }
#ifdef BOT
keys:
#endif
    switch (k) {
    case ' ':
        mode = mode == 2 ? 0 : mode + 1;
        hud_dirty |= H_MODE;
        S_BUILD();
        break;
    case '1': case '2': case '3': case '4':
        item = k - '1';
        mode = 2;
        hud_dirty |= H_MODE;
        S_BUILD();
        break;
    case 'g':
        throw_grenade();
        break;
    case 'r':
        if (rage >= 100 && !rage_t) {
            rage = 0;
            rage_t = 250;
            heat = 0;
            overheat = 0;
            S_RAGE();
            msg("joulupukin raivo!", 2, 40);
            hud_dirty |= H_RAGE | H_HEAT;
        }
        break;
    case 'n':
        if (phase == 1) start_night();
        break;
    case 'p':
    case 3:
        msg("tauko - paina p", 1, 1);
        do {
            while (!frame_flag) ;
            frame_flag = 0;
            k = cbm_k_getin();
            if (dbg_key) { k = dbg_key; dbg_key = 0; }
        } while (k != 'p' && k != 3);
        msg_t = 1;
        break;
    }
}

static void game_update(void) {
    static u8 k;
    ++frame;
    ++dbg_frames;
    if (dbg_cmd == 1) { dbg_cmd = 0; draw_all(); flow_dirty = 1; preview_dirty = 1; }
#ifdef PROF
    if (dbg_cmd == 2) {
        static u8 q;
        static u16 a, b;
        dbg_cmd = 0;
        __asm__("sei");
        a = rline();
        for (q = 0; q < 100; ++q) { dc = pc + 1; drawc(); }
        b = rline(); dbg_sec[10] = b >= a ? b - a : b + 312 - a;
        a = rline();
        for (q = 0; q < 100; ++q) rnd();
        b = rline(); dbg_sec[11] = b >= a ? b - a : b + 312 - a;
        a = rline();
        for (q = 0; q < 100; ++q) { dc = q; }
        b = rline(); dbg_sec[9] = b >= a ? b - a : b + 312 - a;
        __asm__("cli");
    }
#endif
    PT0();
    read_input();
    PT(0);
    if (phase != 3) player_update();
    PT(1);
#ifdef PROF
    prof_st0 = (u8)dbg_steps;
    prof_s0 = dbg_sec[2];
#endif
    zombies_update();
    PT(2);
#ifdef PROF
    dbg_ring[dbg_rp] = (u8)dbg_steps - prof_st0;
    dbg_ring[dbg_rp + 1] = (u8)(dbg_sec[2] - prof_s0);
    dbg_rp = (dbg_rp + 2) & 127;
#endif
    tmp_update();
    PT(3);
    gib_update();
    PT(4);
    grenade_update();
    exq_update();
    sfx_update();
    fade_update();
    PT(5);
    PT(6);
    /* vesianimaatio */
    if ((frame & 15) == 0) memcpy(CHR + 75 * 8, (frame & 16) ? waterA : CHR + 76 * 8, 8);
    if (phase == 2 ? !(frame & 1) : !(frame & 3)) snow_step(phase == 2 || (frame & 4));
    if (phase == 1) {
        if (day_t) {
            --day_t;
            if ((day_t % 50) == 0) hud_dirty |= H_PHASE;
        }
        if (day_t == 0) start_night();
    } else if (phase == 2) {
        if (to_spawn) {
            if (--spawn_t == 0) {
                spawn_t = spawn_int + (rnd() & 15);
                zspawn(SPC[spord[rnd() % nspw]], ztype());
                if (night >= 5 && (rnd() & 1) && to_spawn) zspawn(SPC[spord[rnd() % nspw]], ztype());
            }
        } else if (nz == 0) start_day();
        if ((frame & 127) == 0 && nz) sfx(2, 0x10, 0x0a, 0x03 + (rnd() & 1), -0, 20, 0);
    }
    if (rage_t) {
        --rage_t;
        if ((rage_t & 7) == 0) hud_dirty |= H_RAGE;
        bordcol = (frame & 4) ? 2 : 10;
        if (!rage_t) bordcol = phase == 2 ? 0 : 12;
    } else if (rage >= 100 && (frame & 7) == 0) hud_dirty |= H_RAGE;
    if (shake) { --shake; fscroll = 0x18 | (rnd() & 3); } else fscroll = 0x18;
    if (flash_t) {
        --flash_t;
        fieldbg = flash_t ? (pinv ? 2 : 1) : basebg;
    }
    PT(8);
    if (msg_t && --msg_t == 0) { hud_static(); }
    hud_update();
    PT(7);
    if (php == 0 && phase != 3) {
        phase = 3;
        pdead_t = 150;
        music_start(M_DEATH);
        SPCOL(0) = 2;
        for (k = 0; k < 5; ++k) gib(px, py, k & 1 ? 2 : 10, 136 + (k & 3));
        spr_off(0);
        spr_off(7);
        S_BOOM();
        shake = 20;
    }
    POKE(0xD010, msbx);
}

/* ---------------- otsikko ---------------- */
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
static void title(void) {
    static u8 i, k, t;
    POKE(0xD015, 0);
    music_start(M_TITLE);
    fieldbg = 0;
    hudbg = 0;
    bordcol = 0;
    fscroll = 0x18;
    for (i = 0; i < 25; ++i) clr_row(i, 1);
    big_text(10, 1, "tappo", 1, 2);
    big_text(10, 6, "joulu", 5, 2);
    puts_at(4, 11, "p[iv[ll[ kaiva lunta ja rakenna.", 1);
    puts_at(4, 12, "y]ll[ krampukset kulkevat halvinta", 1);
    puts_at(4, 13, "reitti[: ohjaa ne tappok[yt[viin.", 1);
    puts_at(4, 15, "joystick portti 2, tuli = toimi", 1);
    puts_at(4, 16, "space  tila: ase/kaiva/rakenna", 1);
    puts_at(4, 17, "1-4    valli muuri piikit lahja", 1);
    puts_at(4, 18, "g joulupallo  r raivo  n y] heti", 1);
    puts_at(4, 19, "p tauko", 1);
    if (hiscore) {
        puts_at(12, 21, "enn[tys", 5);
        pnum(20, 21, hiscore, 5, 5);
    }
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
        puts_at(13, 23, (t & 32) ? "paina tulta  " : "             ", 7);
        k = cbm_k_getin();
        if (dbg_key) { k = dbg_key; dbg_key = 0; }
        ojoy = joy;
        if (dbg_mode) joy = dbg_joy; else joy = (~PEEK(0xDC00)) & 0x1F;
        if (((joy & 16) && !(ojoy & 16) && t > 20) || k == ' ' || k == 13) break;
        sfx_update();
    }
    while ((dbg_mode ? dbg_joy : (~PEEK(0xDC00)) & 0x1F) & 16) { while (!frame_flag) ; frame_flag = 0; }
    seed ^= (u16)PEEK(0xD012) << 8 | t;
    if (!seed) seed = 1;
}

static void dead_screen(void) {
    static u8 t;
    score = kills;
    if (score > hiscore) hiscore = score;
    clr_row(0, 2);
    clr_row(1, 2);
    puts_at(1, 0, "pukki kaatui!  y]it[:", 2);
    pnum(26, 0, nightsurv, 2, 1);
    puts_at(1, 1, "tapot:", 2);
    pnum(8, 1, kills, 5, 1);
    puts_at(16, 1, "paina tulta", 7);
    t = 0;
    for (;;) {
        while (!frame_flag) ;
        frame_flag = 0;
        if (t < 255) ++t;
        ojoy = joy;
        if (dbg_mode) joy = dbg_joy; else joy = (~PEEK(0xDC00)) & 0x1F;
        gib_update();
        sfx_update();
        exq_update();
        zombies_update();
        POKE(0xD010, msbx);
        if (t > 50 && (joy & 16) && !(ojoy & 16)) break;
    }
}

/* ---------------- alustus ---------------- */
static void sys_init(void) {
    static u16 i;
    static const u8 *p;
    static u8 code, old;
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
    memcpy(waterA, CHR + 75 * 8, 8);
    POKE(0xDD00, (PEEK(0xDD00) & 0xFC) | 0); /* VIC-pankki 3 */
    POKE(0xD018, 0x02);
    POKE(0x288, 0xC0);
    POKE(0xCC, 1);
    POKE(0x291, 0x80);
    POKE(0xD022, 2);
    POKE(0xD023, 11);
    POKE(0xD025, 0);
    POKE(0xD026, 2);
    POKE(0xD01C, 0x7F);
    POKE(0xD01B, 0);
    POKE(0xD418, 0x0F);
    irq_init();
}

int main(void) {
    sys_init();
    for (;;) {
        title();
        game_init();
        for (;;) {
            while (!frame_flag) {
                if (flow_busy) {
                    if (flow_run(4)) {
                        dbg_flowf = dbg_frames - dbg_flow0;
                        dbg_pops = flow_pops;
                        ++dbg_flown;
                        if (flow_ovf) { flow_dirty = 1; ++dbg_ovfc; }
                        if (phase == 1) preview_dirty = 1;
                    }
                } else if (flow_dirty) {
                    flow_dirty = 0;
                    dbg_flow0 = dbg_frames;
                    flow_start(pc);
                } else if (preview_dirty && phase == 1) {
                    preview_dirty = 0;
                    preview_make();
                }
            }
            frame_flag = 0;
            game_update();
            if (frame_flag) ++dbg_over;

            if (phase == 3 && --pdead_t == 0) break;
        }
        dead_screen();
    }
    return 0;
}
