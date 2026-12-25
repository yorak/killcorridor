package main

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
)

type rgb = color.RGBA

func hex(v uint32) rgb { return rgb{uint8(v >> 16), uint8(v >> 8), uint8(v), 255} }

// C64-flavoured palette.
var (
	cBlack  = hex(0x000000)
	cWhite  = hex(0xffffff)
	cRed    = hex(0xb8404c)
	cBlood  = hex(0x8c1020)
	cBlood2 = hex(0x5c0814)
	cCyan   = hex(0x84ecd8)
	cPurple = hex(0xa050f0)
	cGreen  = hex(0x5cc840)
	cBlue   = hex(0x5060f0)
	cYellow = hex(0xf0ec60)
	cOrange = hex(0xe09040)
	cBrown  = hex(0x8a5a2c)
	cBrownD = hex(0x54340f)
	cDark   = hex(0x505050)
	cGrey   = hex(0x808080)
	cLight  = hex(0xc4c4c8)
	cSkin   = hex(0xf0b898)

	suits = [6]rgb{hex(0xd02c38), hex(0x2f9e3c), hex(0x3c5cf0), hex(0xe8b020), hex(0xa040d8), hex(0x20b8b8)}
)

type pal map[byte]rgb

func art(rows []string, p pal) *ebiten.Image {
	img := image.NewRGBA(image.Rect(0, 0, len(rows[0]), len(rows)))
	for y, r := range rows {
		if len(r) != len(rows[0]) {
			panic("ragged art: " + r)
		}
		for x := range len(r) {
			if c, ok := p[r[x]]; ok {
				img.SetRGBA(x, y, c)
			}
		}
	}
	return ebiten.NewImageFromImage(img)
}

// char renders a C64 multicolour character with its own colour.
func char(code int, own rgb) *ebiten.Image {
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for y, b := range c64Chars[code] {
		for x := range 4 {
			var c rgb
			switch b >> (6 - 2*x) & 3 {
			case 0:
				continue
			case 1:
				c = cRed
			case 2:
				c = cDark
			case 3:
				c = own
			}
			img.SetRGBA(x*2, y, c)
			img.SetRGBA(x*2+1, y, c)
		}
	}
	return ebiten.NewImageFromImage(img)
}

func mirror(rows []string) []string {
	out := make([]string, len(rows))
	for i, r := range rows {
		b := []byte(r)
		for l, h := 0, len(b)-1; l < h; l, h = l+1, h-1 {
			b[l], b[h] = b[h], b[l]
		}
		out[i] = string(b)
	}
	return out
}

var (
	artPal = pal{'k': cBlack, 'w': cWhite, 'r': hex(0xd02c38), 'n': cBrown, 'N': cBrownD, 'y': cYellow,
		'g': cGreen, 'G': cDark, 's': cSkin, 'c': cCyan, 'l': cLight, 'o': cOrange, 't': hex(0xb07838)}

	crateArt = []string{
		"NNNNNNNN",
		"NtttttnN",
		"NNtnnNnN",
		"NtNnNnnN",
		"NtnNNnnN",
		"NtNnnNnN",
		"NNnnnnNN",
		"NNNNNNNN",
	}
	crateHurt = []string{
		"NNN.NNNN",
		"NtttN.nN",
		"NNtn.NnN",
		"NtNN.nnN",
		".tn.NnnN",
		"N.NnnNn.",
		"NNn.nnNN",
		"NNNN.NNN",
	}
	giftArt = []string{
		".yy..yy.",
		"..yyyy..",
		"rrryyrrr",
		"rrryyrrr",
		"yyyyyyyy",
		"rrryyrrr",
		"rrryyrrr",
		"kkkkkkkk",
	}
	spikesArt = []string{ // a loose bundle of spikes
		"..l...l.",
		"..l...l.",
		".lwl.lwl",
		".lwl.lwl",
		"l.Gl.Gl.",
		"lwNNNNNN",
		"lwnnnnnn",
		"NNNNNNNN",
	}
	deerA = []string{
		"............t.t.t.",
		"............tttt..",
		".............tt...",
		"............nnnn..",
		"............nnwnnr",
		"...........nnnnnn.",
		".nnnnnnnnnnnrr....",
		"wnnnnnnnnnnnnr....",
		".nnnnnnnnnnnn.....",
		".nnnnnnnnnnn......",
		".nn.......nnn.....",
		"nn..........nn....",
		"N............N....",
	}
	deerB = []string{
		"............t.t.t.",
		"............tttt..",
		".............tt...",
		"............nnnn..",
		"............nnwnnr",
		"...........nnnnnn.",
		".nnnnnnnnnnnrr....",
		"wnnnnnnnnnnnnr....",
		".nnnnnnnnnnnn.....",
		".nnnnnnnnnnn......",
		"..nn.....nn.......",
		"...nn...nn........",
		"....N...N.........",
	}
	sleighArt = []string{
		"..................w.........",
		"..................rrr.......",
		"....yy..yy.......rrrrr......",
		".....yyyy........wwwww......",
		"..gggyyggg.......ssks.......",
		"..gggyygggnnnn..wwwwss......",
		"rrrrrrrnnNnnnnn.wwwwwrr.....",
		"rryyrrrnnNnnnnn.rrwwrrrrkk..",
		"rryyrrrnnNnnnnnrrrrrrrr.....",
		"rrrrrrrrrrrrrrrrrrrrrrrrrr.r",
		"yyyyyyyyyyyyyyyyyyyyyyyyyyrr",
		".rrrrrrrrrrrrrrrrrrrrrrrrrr.",
		"..rrrrrrrrrrrrrrrrrrrrrrrr..",
		"....l.......l.......l.......",
		"....l.......l.......l.....l.",
		"lllllllllllllllllllllllllll.",
	}
	ghostArt = []string{
		"...ww.....",
		"..www.....",
		".wwwwww...",
		".wwwwwww..",
		"wwkwwkwww.",
		"wwkwwkwww.",
		"wwwwwwwww.",
		"wwwkkwwww.",
		"wwwwwwwww.",
		"wwwwwwwww.",
		"ww.www.ww.",
		"w...w...w.",
	}
	chuteArt = []string{
		"...rrrwww...",
		".rrrrwwwwrr.",
		"rrrrrwwwwrrr",
		"rrrrwwwwwrrr",
		"l....ll....l",
		".l...ll...l.",
		"..l..ll..l..",
		"...l.ll.l...",
	}
)

type sprites struct {
	snow         [2][3]*ebiten.Image // day, night
	pit, spike   *ebiten.Image
	water        [2]*ebiten.Image
	hole         *ebiten.Image
	rubble       *ebiten.Image
	solid        map[uint8][2]*ebiten.Image // whole, damaged
	routeX       *ebiten.Image
	zomb         [4][2][2][2]*ebiten.Image // type, wounded, left, frame
	zombW        [4]*ebiten.Image          // white hit flash
	bauble, cane *ebiten.Image
	bundle       [3]*ebiten.Image
	deer         [2][2]*ebiten.Image // left, frame
	sleigh       [2]*ebiten.Image
	ghost, chute *ebiten.Image
	glow         *ebiten.Image
	santa        [sim6]*ebiten.Image
	santaPix     []byte
	white        *ebiten.Image
	shadow       *ebiten.Image
}

const (
	sim6   = 6
	santaW = 12
	santaH = 13
	outW   = santaW + 2 // with the outline
	outH   = santaH + 2
)

func (s *sprites) init() {
	for k := range 3 {
		s.snow[0][k] = char(64+k, cWhite)
		s.snow[1][k] = char(64+k, hex(0x9098b0))
	}
	s.pit = char(70, hex(0x6e4a26))
	s.spike = char(73, cLight)
	s.water = [2]*ebiten.Image{char(75, cCyan), char(76, cCyan)}
	s.hole = char(77, cBlack)
	s.rubble = char(94, cBrown)
	s.routeX = char(79, cYellow)
	s.solid = map[uint8][2]*ebiten.Image{
		16: {char(80, cWhite), char(81, cWhite)},
		17: {char(83, cGreen), char(84, cGreen)},
		18: {art(crateArt, artPal), art(crateHurt, artPal)},
		19: {art(giftArt, artPal), art(giftArt, artPal)},
		20: {char(78, cGrey), char(78, cGrey)},
	}
	zc := [4]rgb{cPurple, cGreen, cCyan, cWhite}
	for t := range 4 {
		for i := range 8 {
			s.zomb[t][i>>2][i>>1&1][i&1] = char(104+t*8+i, zc[t])
		}
		img := image.NewRGBA(image.Rect(0, 0, 8, 8))
		for y, b := range c64Chars[104+t*8] {
			for x := range 8 {
				if b>>(6-x/2*2)&3 != 0 {
					img.SetRGBA(x, y, cWhite)
				}
			}
		}
		s.zombW[t] = ebiten.NewImageFromImage(img)
	}
	s.bauble, s.cane = char(136, cYellow), char(137, cWhite)
	s.bundle = [3]*ebiten.Image{art(crateArt, artPal), art(spikesArt, artPal), art(giftArt, artPal)}
	for f, a := range [2][]string{deerA, deerB} {
		s.deer[0][f], s.deer[1][f] = art(a, artPal), art(mirror(a), artPal)
	}
	s.sleigh = [2]*ebiten.Image{art(sleighArt, artPal), art(mirror(sleighArt), artPal)}
	s.ghost, s.chute = art(ghostArt, artPal), art(chuteArt, artPal)

	const r = 32
	g := image.NewRGBA(image.Rect(0, 0, 2*r, 2*r))
	for y := range 2 * r {
		for x := range 2 * r {
			dx, dy := float64(x)+.5-r, float64(y)+.5-r
			// banded, so the light looks as low-resolution as everything else
			d := int((1 - (dx*dx+dy*dy)/(r*r)) * 6)
			if d > 0 {
				v := uint8(d * 42)
				g.SetRGBA(x, y, rgb{v, v, v, v})
			}
		}
	}
	s.glow = ebiten.NewImageFromImage(g)
	s.white = ebiten.NewImage(1, 1)
	s.white.Fill(cWhite)
	s.shadow = art([]string{"..kkkkkk..", "kkkkkkkkkk", "..kkkkkk.."}, artPal)
	for i := range s.santa {
		s.santa[i] = ebiten.NewImage(outW, outH)
	}
	s.santaPix = make([]byte, outW*outH*4)
}

// drawSanta repaints player i's sprite: facing picks the C64 frame, blood soaks it pixel by pixel.
func (s *sprites) drawSanta(i, frame int, left bool, blood float64, flash rgb) *ebiten.Image {
	rows := santaArt[frame]
	suit := suits[i]
	at := func(x, y int) byte {
		if x < 0 || y < 0 || x >= santaW || y >= santaH {
			return '.'
		}
		if left {
			return rows[y][5-x/2]
		}
		return rows[y][x/2]
	}
	for oy := range outH {
		for ox := range outW {
			x, y := ox-1, oy-1
			var c rgb
			k := at(x, y)
			switch k {
			case 's':
				c = cWhite
				if y == 4 && frame != 2 && frame != 3 {
					c = cSkin
				}
			case 'r':
				c = suit
			case 'b':
				c = hex(0x181818)
			default:
				if at(x-1, y) != '.' || at(x+1, y) != '.' || at(x, y-1) != '.' || at(x, y+1) != '.' {
					c = hex(0x202028)
				}
			}
			if k != '.' && flash.A != 0 {
				c = flash
			} else if h := blotch(x, y, i); (k == 's' || k == 'r') && h < blood*0.85 {
				c = cBlood
				if k == 'r' || h < blood*0.3 {
					c = cBlood2
				}
			}
			copy(s.santaPix[(oy*outW+ox)*4:], []byte{c.R, c.G, c.B, c.A})
		}
	}
	s.santa[i].WritePixels(s.santaPix)
	return s.santa[i]
}

// blotch gives every suit pixel its own order of getting stained, in clumps and from the hem up.
func blotch(x, y, seed int) float64 {
	n := func(a, b int) float64 {
		h := uint32(a*374761393+b*668265263+seed*974711) * 1274126177
		h ^= h >> 15
		return float64(h*2246822519>>8&0xffff) / 65536
	}
	return 0.55*n(x/2, y/2) + 0.3*n(x+50, y) + 0.15*(1-float64(y)/santaH)
}
