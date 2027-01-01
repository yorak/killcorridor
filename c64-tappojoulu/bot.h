/* Pelitestibotti (vain -DBOT, dbg_mode = 2). Ohjaa jokaista pelaajaa pelkillä ohjainbiteillä
   (pl.joy), eli pelaa samoilla säännöillä kuin ihminen.
   bot_lvl 0: rakentaa ja ampuu, 1: ampuu vain, 2: ei tee mitään,
   3 ahne: avaa joka lahjan ja vaihtaa aina pyssyä, rakentaa vasta sitten,
   4 glögi: hoipertelee ja räiskii umpimähkään, 5 pasifisti: rakentaa, mutta yöllä vain karkaa
   6 ihminen: rakentaa ja ampuu, mutta reagoi viiveellä (h_del), herpaantuu (h_laps), tähtää ohi ja rakentaa
   väärään ruutuun (h_err), sivuaskeltaa tähtäyslinjalle ja karkaa vähissä voimissa. Luonteet pelaajittain, human.py arpoo ne
   Suunnitelma: puuseinäkehä kentän keskelle, aukko itään, piikit ja kuopat aamun reitille,
   valot reitin lähimpiin kuusiin. Yöllä seistään aukon linjalla. */
/* botin koodi on KERNALin alla kuten julkaisun soitin (c64.cfg) */
#pragma code-name(push, "HI")
#pragma rodata-name(push, "HI")
#pragma codesize(push, 100) /* tila loppuu kesken, nopeus riittää */
#define B_GREEDY 3
#define B_DRUNK 4
#define B_PACIFIST 5
#define B_HUMAN 6
/* vuoro = 2 ruutua. DATA-lohkossa, koska muuttujamuisti on täynnä */
u8 h_del[4] = {7, 8, 9, 10};  /* reaktioaika vuoroina, enintään 15 */
u8 h_err[4] = {16, 24, 32, 40}; /* virheen todennäköisyys / 256: tähtäys, rakennusruutu */
u8 h_laps[4] = {1, 2, 2, 3};  /* herpaantumisen todennäköisyys vuorossa / 512 */
u8 h_greedy[4] = {0, 1, 0, 1}; /* vaihtaa pyssyä aina kun näkee uuden */
u16 h_oops[3] = {0, 0, 0};    /* tehdyt virheet: tähtäys, rakennus, herpaantuminen */
static u8 h_q[64] = {0}, h_i[4] = {0}, h_wait[4] = {0}, h_off[4] = {0};
static u8 h_in = 0, h_nd = 0, h_ax = 0, h_ay = 0, h_nx = 0, h_ny = 0; /* lähimmän hirviön etäisyys ja suunta */
u8 bot_lvl, bot_lag; /* bot_lag 32: joka toinen 0,6 s pätkä menee ihmetellessä */
u16 bot_stuck[4];
/* RAM I/O-alueen alla: game_update vaihtaa sen näkyviin botin ajaksi, joten botti ei saa koskea laitteisiin */
static u8 *const bdist[4] = {(u8 *)0xD000, (u8 *)0xD400, (u8 *)0xD800, (u8 *)0xDC00};
static u16 bgoal[4] = {0xffff, 0xffff, 0xffff, 0xffff};
static u8 bage[4], blast[4], bcnt[4];
u16 bskip[4], bopc[4], btgt[4], bstand[4]; /* suunnitelma muistissa: kohde ja seisomaruutu */
u8 bface[4], bitem[4], bwait[4];
#define bq ((u16 *)0xB800) /* 256 alkiota; $BA00-$BDFF: sys.s ja main.c, C-pino $C000:sta alas */
static const u8 DIR3[9] = {5, 6, 7, 4, 255, 0, 3, 2, 1};
static const u8 JB[8] = {8, 10, 2, 6, 4, 5, 1, 9};

static const u8 BRANGE[NGUN] = {14, 7, 14, 12}; /* pyssyjen kantama, fast.s */
#define CELL(x, y) ((y) * 40 + (x))
/* kehän ruudut ilman kulmia (hirviöt eivät kulje vinottain) ja aukon jatkokäytävä */
static const u16 BWALL[] = {
    CELL(25, 10), CELL(25, 12), CELL(25, 9), CELL(25, 13),
    CELL(24, 8), CELL(24, 14), CELL(23, 8), CELL(23, 14), CELL(22, 8), CELL(22, 14), CELL(21, 8), CELL(21, 14),
    CELL(20, 8), CELL(20, 14), CELL(19, 8), CELL(19, 14), CELL(18, 8), CELL(18, 14),
    CELL(17, 8), CELL(17, 14), CELL(16, 9), CELL(16, 13), CELL(16, 10), CELL(16, 12), CELL(16, 11),
    CELL(26, 10), CELL(26, 12), CELL(27, 10), CELL(27, 12)};
#define NWALL (sizeof(BWALL) / 2)

static void bfs(u16 goal) {
    static u8 h, t, k, d;
    static u16 c, n;
    static u8 *bd;
    bd = bdist[pi];
    memset(bd, 255, NC);
    bd[goal] = 0;
    bq[0] = goal;
    h = 0; t = 1;
    while (h != t) {
        c = bq[h++];
        if (c == pl.pc) break; /* loppu ei kiinnosta: lyhyt matka = lyhyt haku */
        d = bd[c] + 1;
        if (d == 255) continue;
        for (k = 0; k < 4; ++k) {
            n = c + NOFF[k];
            if (bd[n] == 255 && map[n] < 16) { bd[n] = d; bq[t++] = n; }
        }
    }
    bgoal[pi] = goal;
    bage[pi] = 250;
}
static u8 bofs = 255; /* kääntyminen liikuttaa pari pikseliä: seiso kohteesta vähän taaempana */
/* kohti ruudun c keskipistettä; 1 = perillä */
static u8 bto(u16 c) {
    static u8 y, j;
    static u16 cx, cy;
    y = (u8)(c / 40);
    cx = ((c - ROW[y]) << 3) + 4;
    cy = (y << 3) + 4;
    if (bofs != 255) { cx -= DX[bofs] * 2; cy -= DY[bofs] * 2; }
    j = 0;
    if (pl.px > cx + 1) j |= 4; else if (pl.px + 1 < cx) j |= 8;
    if (pl.py > cy + 1) j |= 1; else if (pl.py + 1 < cy) j |= 2;
    pl.joy = j;
    return !j;
}
/* 0 matkalla, 1 perillä, 2 ei reittiä */
static u8 bnav(u16 goal) {
    static u8 k, bd, d;
    static u16 n, bn;
    if (bgoal[pi] != goal || --bage[pi] == 0 || (bdist[pi][pl.pc] == 255 && bage[pi] < 225)) bfs(goal);
    if (pl.pc == goal) { k = bto(goal); bofs = 255; return k; }
    bofs = 255;
    bd = bdist[pi][pl.pc];
    if (bd == 255) return 2;
    bn = goal;
    for (k = 0; k < 4; ++k) {
        n = pl.pc + NOFF[k];
        d = bdist[pi][n];
        if (d < bd) { bd = d; bn = n; }
    }
    bto(bn);
    /* jumissa samassa ruudussa: laske reitti uudelleen ja nytkähdä */
    if (pl.pc == bopc[pi]) {
        if (++bcnt[pi] > 60) {
            if (bcnt[pi] == 61) { ++bot_stuck[pi]; bgoal[pi] = 0xffff; }
            pl.joy = JB[rnd() & 7];
            if (bcnt[pi] > 72) bcnt[pi] = 0;
        }
    } else { bopc[pi] = pl.pc; bcnt[pi] = 0; }
    return 0;
}
/* kohteelle t seisomaruutu: naapuri, joka on lähinnä ja mieluiten kehän sisällä. 0 = ei ole */
static u8 baim(u16 t) {
    static u8 k, bd, d, x, y, q;
    static u16 n;
    bd = 255;
    btgt[pi] = t;
    y = (u8)(t / 40);
    x = (u8)(t - ROW[y]);
    for (k = 0; k < 4; ++k) {
        n = t + NOFF[k];
        if (map[n] >= 16) continue;
        d = near_cell(pi, x + (k == 2 ? -1 : k == 3), y + (k == 0 ? -1 : k == 1));
        q = x + (k == 2 ? -1 : k == 3); d += q > 20 ? q - 20 : 20 - q;
        q = y + (k == 0 ? -1 : k == 1); d += q > 11 ? q - 11 : 11 - q;
        if (d < bd) { bd = d; bstand[pi] = n; bface[pi] = k == 0 ? 2 : k == 1 ? 6 : k == 2 ? 0 : 4; }
    }
    return bd != 255;
}
/* käytä tavaraa: mene viereen, käänny, tuli. 0 = ei onnistu */
static u8 buse(void) {
    static u8 k;
    if (pl.pc == bstand[pi] && pl.pdir == bface[pi] && !inpbox(btgt[pi])) {
        if (!(pl.ojoy & 16)) pl.joy = 16;
        return 1;
    }
    bofs = bface[pi];
    k = bnav(bstand[pi]);
    if (k == 2) return 0;
    if (k == 0) return 1;
    pl.joy = JB[bface[pi]];
    return 1;
}
/* jatka vanhaa kohdetta niin kauan kuin se kelpaa (oma runko saa olla hetken päällä), muuten uusi suunnitelma */
static u16 bplan(void);
static u8 bwork(void) {
    static u16 t;
    if (!btgt[pi] || bitem[pi] != pl.item || !(can_use(btgt[pi]) || inpbox(btgt[pi])) || map[bstand[pi]] >= 16) {
        if (bwait[pi]) { --bwait[pi]; return 0; }
        bitem[pi] = pl.item;
        btgt[pi] = 0;
        t = bplan();
        if (t && bot_lvl == B_HUMAN && rnd() < h_err[pi]) { /* sormi lipsahtaa: viereinen ruutu */
            t += NOFF[rnd() & 3];
            ++h_oops[1];
            if (!can_use(t)) t = 0;
        }
        if (!t) { bwait[pi] = 25; return 0; }
        if (!baim(t)) { bskip[pi] = t; btgt[pi] = 0; return 0; }
    }
    if (buse()) return 1;
    bskip[pi] = btgt[pi];
    bwait[pi] = 100; /* turha koko kentän haku ei saa viedä ruutuaikaa */
    btgt[pi] = 0;
    pl.joy = 0;
    return 0;
}
#define DIGGABLE(t) ((t) == T_GRASS || (t) == T_RUBBLE || (t) == T_ROCK || (t) == T_BLOCK)
static u16 bplan(void) { /* 0 = ei kohdetta */
    static u8 k, x, y, t, b, d;
    static u16 c, bc;
    switch (pl.item) {
    case I_SHOVEL: /* kuoppia ja piikkejä aamun reitille, tulilinjan päähän keskustasta */
    case I_SPIKE:
        b = 255; bc = 0;
        for (y = 4; y < 19; ++y) for (x = 7; x < 34; ++x) {
            c = ROW[y] + x;
            if ((fl[c] & (FL_PATH | FL_THING)) != FL_PATH || c == bskip[pi]) continue; /* lahjan päälle ei voi rakentaa */
            t = map[c];
            d = route[c];
            if (d < 7 || d > 18 || (t != T_GRASS && t != T_RUBBLE && (t != T_PIT || pl.item != I_SPIKE))) continue;
            if (pi & 1) d ^= 31;
            if (d < b) { b = d; bc = c; }
        }
        return bc;
    case I_BLOCK:
        for (k = 0; k < NWALL; ++k) {
            y = pi > 1 ? (k + (bot_lvl == B_HUMAN ? 4 : NWALL / 2)) % NWALL : k; /* jokainen aloittaa eri kohdasta, ihmiset vierekkäin */
            c = BWALL[pi & 1 ? NWALL - 1 - y : y];
            t = map[c];
            if ((t == T_GRASS || t == T_RUBBLE || t == T_PIT) && !(fl[c] & FL_THING) && c != bskip[pi]) return c; /* ei piikkien eikä lahjan päälle */
        }
        break;
    case I_LIGHT:
        b = 60; bc = 0;
        for (y = 2; y < 21; ++y) for (x = 18; x < 38; ++x) {
            c = ROW[y] + x;
            if (map[c] != T_TREE || c == bskip[pi]) continue;
            d = (x > 27 ? x - 27 : 27 - x) + (y > 11 ? y - 11 : 11 - y);
            d ^= pi;
            for (k = 0; k < 8; ++k) if (fl[c + DOFF[k]] & FL_PATH) break;
            if (k == 8) d += 25; /* mieluiten reitin varrelta */
            if (d < b) { b = d; bc = c; }
        }
        return bc;
    }
    return 0;
}
u8 bot_keep; /* 1 = älä hae lahjoja */
/* lahja, tai pyssy jos kädessä on vielä vakiopyssy; haku harvoin, muuten vanha kohde */
static u16 bgift[4];
static u8 bfetch(void) {
    static u16 c;
    static u8 f;
    c = bgift[pi];
    if (pl.gun && bot_lvl != B_GREEDY && !(bot_lvl == B_HUMAN && h_greedy[pi])) return 0; /* yksi vaihto riittää, paitsi ahneelle */
    f = FL_GIFT | FL_GUN;
    if (bot_keep || (!c && ((frame >> 1) & 31))) return 0;
    if (!c || !(fl[c] & f)) {
        bgift[pi] = 0;
        for (c = 7 * 40; c < 16 * 40; ++c) if ((fl[c] & f) && c != bskip[pi]) break;
        if (c == 16 * 40) return 0;
        bgift[pi] = c;
    }
    if (bnav(c) != 2) return 1;
    bskip[pi] = c;
    bgift[pi] = 0;
    return 0;
}
static void bot_day(void) {
    if (pl.item && blast[pi] != pl.item) { ++bot_got[pi][pl.item]; bwait[pi] = 0; }
    blast[pi] = pl.item;
    if (bot_lvl == B_GREEDY && bfetch()) return;
    if (pl.item && bwork()) return;
    if (bfetch()) return;
    bnav(CELL(22, 11) + ((pi & 1) << 1)); /* reen lavan kohdalle */
}
static void bot_night(void) {
    static u8 i, bd, d, ax, ay, best, bdir, pxc, pyc, dd, s2, nd, nx, ny;
    static s8 dx, dy;
    static u16 c;
    pxc = (u8)(pl.px >> 3);
    pyc = (u8)(pl.py >> 3);
    /* seinä lentää kohti: sivuun, jos on tilaa (hidas novice ei ehdi) */
    if (rk_on && !bot_lag && near_cell(pi, (u8)(pr_c % 40), (u8)(pr_c / 40)) <= 1) {
        bd = 0; bdir = 255;
        for (i = 0; i < 4; ++i) {
            c = pl.pc + NOFF[i];
            if (map[c] >= 16 || occ[c] || map[c + NOFF[i]] >= 16 || occ[c + NOFF[i]]) continue;
            c += NOFF[i];
            d = (u8)(c / 40);
            ax = (u8)(c - ROW[d]);
            nx = (u8)(pr_c / 40);
            ny = (u8)(pr_c - ROW[nx]);
            ay = (d > nx ? d - nx : nx - d) + (ax > ny ? ax - ny : ny - ax);
            if (ay > bd) { bd = ay; bdir = i; }
        }
        if (bdir != 255) { pl.joy = 1 << bdir; return; }
    }
    bd = nd = 255;
    best = 255;
    for (i = 0; i < nz; ++i) {
        d = zlist[i];
        dx = (s8)(zx[d] - pxc);
        dy = (s8)(zy[d] - pyc);
        ax = dx < 0 ? -dx : dx;
        ay = dy < 0 ? -dy : dy;
        d = ax > ay ? ax : ay;
        if (d < nd) { nd = d; h_ax = ax; h_ay = ay; nx = (dx < 0 ? 0 : dx > 0 ? 2 : 1); ny = (dy < 0 ? 0 : dy > 0 ? 6 : 3); }
        if ((dx && dy && ax != ay) || d >= bd || d >= BRANGE[pl.gun]) continue;
        dd = DIR3[(dy < 0 ? 0 : dy > 0 ? 6 : 3) + (dx < 0 ? 0 : dx > 0 ? 2 : 1)];
        if (dd == 255) continue;
        c = pl.pc;
        for (s2 = 1; s2 < d; ++s2) { c += DOFF[dd]; if (map[c] >= 16) break; }
        if (s2 < d) continue;
        bd = d; best = 1; bdir = dd;
    }
    h_nd = nd; h_nx = nx; h_ny = ny;
    if (bot_lvl == B_HUMAN && pl.php < 35 && nd <= 3) best = 255, nd = 2; /* henki ennen tappoja */
    if (bot_lvl == B_PACIFIST) { best = 255; if (nd <= 4) nd = 2; } /* ei ammu, karkaa ajoissa */
    if (best != 255 && !pl.overheat) {
        h_in = 0x80 | bdir | (bd <= 2 ? 0x40 : 0);
        if (pl.pdir != bdir) { pl.joy = JB[bdir]; return; }
        pl.joy = 16;
        /* ihminen peruuttaa ampuessaan, kun hirviö on iholla */
        if (bd <= 2) pl.joy |= JB[(bdir + 4) & 7];
        return;
    }
    if (nd <= 2) { /* karkuun */
        dd = DIR3[ny + nx];
        if (dd != 255) pl.joy = JB[(dd + 4) & 7];
        return;
    }
    if (bot_lvl == B_HUMAN) {
        if (nd <= 8 && !pl.overheat) { /* askel sivuun samalle linjalle lähimmän kanssa */
            pl.joy = h_ax < h_ay ? (nx == 0 ? 4 : nx == 2 ? 8 : 0) : (ny == 0 ? 1 : ny == 6 ? 2 : 0);
            if (pl.joy) return;
        }
        bnav(CELL(19, 10) + (pi & 1) * 3 + (pi >> 1) * 80);
        return;
    }
    bnav(PSTART - 2 + pi);
}
/* ihminen: sama suunnitelma kuin rakentajalla, mutta toteutus myöhässä ja välillä pielessä */
static void bot_human(void) {
    static u8 j, d, *q;
    if (pl.pinv) h_wait[pi] = 0; /* osuma herättää */
    if (h_wait[pi]) { --h_wait[pi]; return; }
    if ((rnd() & 1) && rnd() < h_laps[pi]) {
        h_wait[pi] = (phase == 1 ? 20 : 8) + (rnd() & 31);
        ++h_oops[2];
        return;
    }
    if (phase == 1) {
        /* aamulla katsotaan reittiä ja sovitaan, kuka tekee mitä */
        if (!pl.item && !sl_st && DAY_T[crew] - day_t < SLCALL[crew][1]) return;
        bot_day();
        return;
    }
    h_nd = 255;
    h_in = 0;
    bot_night();
    if (h_nd > 10) return; /* rauhassa ei ole kiire */
    /* havainto ja päätös tulevat myöhässä, mutta sormet osaavat: suunta käännetään ja tuli painetaan nykytilan mukaan.
       h_in: $80 = ammu suuntaan (bitit 0-2), $40 = peruuta samalla; muuten ohjaimen suunta */
    q = h_q + (pi << 4);
    j = h_i[pi] = (h_i[pi] + 1) & 15;
    q[j] = h_in ? h_in : pl.joy;
    j = q[(j - h_del[pi]) & 15];
    if (!(rnd() & 63) && rnd() < h_err[pi]) { h_off[pi] = 8; ++h_oops[0]; } /* sekoaa suunnissa kolmannessekunniksi */
    if (j & 0x80) {
        d = j & 7;
        if (h_off[pi]) { --h_off[pi]; d = (d + 1) & 7; }
        if (pl.pdir != d) pl.joy = JB[d];
        else pl.joy = j & 0x40 ? 16 | JB[(d + 4) & 7] : 16;
    } else pl.joy = j;
}
/* horjahtaa uuteen suuntaan noin kolmesti sekunnissa, liipaisin pohjassa puolet ajasta */
static u8 bsway[4];
static void bot_drunk(void) {
    if (((u8)(frame >> 1) & 7) == 0) bsway[pi] = JB[rnd() & 7] | (rnd() & 16);
    pl.joy = bsway[pi];
}
/* kutsutaan joka toinen ruutu, pelaajat vuorotellen: kevyempi, ja reaktio on inhimillisempi */
static void bot(void) {
    pl.joy = 0;
    if ((u8)frame & bot_lag) return;
    if (bot_lvl == 2 || pl.on != ALIVE) return;
    if (bot_lvl == B_DRUNK) { bot_drunk(); return; }
    if (bot_lvl == B_HUMAN) { bot_human(); return; }
    if (phase == 1) { if (bot_lvl != 1) bot_day(); else if (!bfetch()) bnav(PSTART - 1 + pi); }
    else if (phase == 2) bot_night();
}
#pragma codesize(pop)
#pragma rodata-name(pop)
#pragma code-name(pop)
