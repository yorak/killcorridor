"""When everything happens, in seconds. The score, the pictures and the voice all read it from here."""
BAR = .7184  # the night song: 12 steps of 3 frames
RATING, SERVER = 0.0, 3.0
STICK = SERVER + 6.2
PRICES, TOOK, SOLD = (.95, 1.85, 2.75), (3.3, 4.72), 5.75  # after STICK; the hand pulls at 4.72
STUCK = STICK + 7.0
GOOD = STUCK + 5.2
BOOT = GOOD + 1.5
LOADING = BOOT + 1.9
TITLE = LOADING + 2.6
JINGLE = 1.9153  # a bar of the title song, which plays from TITLE to NIGHT: 16 steps of 6 frames
TALK = TITLE + 2 * JINGLE
WORDS = (.15, 1.62, 3.0, 4.85)  # after TALK: real elfish, no, Finnish; the land of Santa, no, Joulupukki
PAIRS = TALK + 3 * JINGLE  # a painting, then what the machine makes of it
PAINT = PIXEL = JINGLE
CAST = PAIRS + 6 * JINGLE
GRID = CAST + 2.36
FILLS = CAST + 2 * JINGLE
NIGHT = FILLS + 3 * JINGLE
bar = lambda n: NIGHT + BAR * (n + 2 * min(1, max(0, (n - 24) / 2)))  # bars 24 and 25 are in bullet time
LAST = bar(36)  # the play runs down under one long note
VELVET = LAST + 5.0
EDITION = VELVET + 7.4
CARD = EDITION + 5.6
STING = CARD + 7.6
END = STING + 5.6
ASK = 'LOAD"GTA VI",8,1'  # typed in the last scene
TYPING = len(ASK) / 1.75  # keys a second

VOICE = [  # when, which line (voice/NAME.wav), how loud
    (SERVER + .5, "car", 1),
    (STICK + TOOK[0], "the_machines", 1),
    (STICK + TOOK[1], "took", 1),
    (STUCK + .3, "stuck", 1),
    (GOOD + .06, "good", 1.3),
    *((TALK + t, n, 1.3) for t, n in zip(WORDS, ("elfish", "finnish", "santa", "joulupukki"))),
    (PAIRS + .1, "forests", 1.1),
    (PAIRS + PAINT + PIXEL + .1, "monsters", 1.1),
    (PAIRS + 2 * (PAINT + PIXEL) + .1, "heroes", 1.1),
    (CAST + .1, "cast", 1.4),
    (FILLS + .3, "fills", 1),
    (bar(8), "two", 1.5),
    (VELVET + .4, "collector", 1),
    (CARD + 1.0, "afford", 1.1),
]
