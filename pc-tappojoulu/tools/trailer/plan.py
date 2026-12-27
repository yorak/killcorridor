"""When everything happens, in seconds. The score, the pictures and the voice all read it from here."""
BAR = 1.2  # three beats of the carol
RATING, STUDIO, PEACE, OUTAGE = 0.0, 3.0, 5.6, 15.4
FOREST = OUTAGE + 3.2
EVERYONE, NAUGHTY = FOREST + 3.6, FOREST + 6.2
ROAR = FOREST + 9.0
FACE = ROAR + 2.6
SHOUT = FACE + 5.6
DROP = SHOUT + 2.0
CARDS = DROP + 8 * BAR
RULES = CARDS + 6 * BAR
HUSH = RULES + 6 * BAR
BATTLE = HUSH + 4 * BAR
WHITE = BATTLE + 7 * BAR
TITLE = WHITE + .9
QUOTES = TITLE + 3.6
CARD = QUOTES + 4.2
STING = CARD + 7.0
SCARE = STING + 3.0
LAST = SCARE + .75
END = LAST + 3.4

EYES = [FOREST + a for a in (.5, 1.7, 2.6, 3.4, 4.1, 4.8, 5.5)] + [NAUGHTY + .04 * i for i in range(8)] + [FOREST + 7.4]

VOICE = [  # when, which line (voice/NAME.wav), how loud
    (PEACE + 1.6, "peace", 1),
    (PEACE + 5.4, "alone", 1),
    (FOREST + 1.1, "year", 1),
    (EVERYONE + .25, "everyone", 1.1),
    (NAUGHTY - .91, "naughty", 2.2),
    (FACE + .45, "list", 1.1),
    (FACE + 1.95, "twice", 1.1),
    (FACE + 3.63, "reloaded", 1.25),
    (HUSH + .4, "xmas", 1),
    (HUSH + 1.9, "stirring", 1.1),
    (TITLE + .85, "title", 2.3),
    (CARD + 2.6, "couch", 1),
]
