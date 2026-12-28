"""When everything happens, in seconds. The score, the pictures and the voice all read it from here."""
BAR = .7184  # the night song: 12 steps of 3 frames
RATING, SERVER = 0.0, 3.0
STICK = SERVER + 6.2
STUCK = STICK + 4.6
GOOD = STUCK + 5.2
BOOT = GOOD + 1.5
LOADING = BOOT + 1.9
TITLE = LOADING + 2.6
PAIRS = TITLE + 3.4  # a painting, then what the machine makes of it
PAINT, PIXEL = 1.7, 1.5
CAST = PAIRS + 3 * (PAINT + PIXEL)
FILLS = CAST + 2.4 + 2.0
NIGHT = FILLS + 5.4
bar = lambda n: NIGHT + BAR * (n + 2 * min(1, max(0, (n - 24) / 2)))  # bars 24 and 25 are in bullet time
VELVET = bar(36) + .5
EDITION = VELVET + 7.4
CARD = EDITION + 5.6
STING = CARD + 7.6
END = STING + 5.6

VOICE = [  # when, which line (voice/NAME.wav), how loud
    (SERVER + .5, "car", 1),
    (STICK + .3, "took", 1),
    (STUCK + .3, "stuck", 1),
    (GOOD + .06, "good", 1.3),
    (PAIRS + .1, "forests", 1.1),
    (PAIRS + PAINT + PIXEL + .1, "monsters", 1.1),
    (PAIRS + 2 * (PAINT + PIXEL) + .1, "heroes", 1.1),
    (CAST + .1, "cast", 1.1),
    (FILLS + .3, "fills", 1),
    (bar(8), "two", 1.5),
    (VELVET + .4, "collector", 1),
    (CARD + 1.0, "afford", 1.1),
]
