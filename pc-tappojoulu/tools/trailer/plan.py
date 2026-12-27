"""When everything happens, in seconds. The score, the pictures and the voice all read it from here."""
BAR = 1.2  # three beats of the carol
RATING, STUDIO, PEACE, DAYS, OUTAGE = 0.0, 3.0, 5.6, 14.8, 19.2
FOREST = 22.4
ROAR = 30.4
FACE = 33.0
SHOUT = 38.6
DROP = 40.6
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

EYES = [FOREST + a for a in (.5, 1.7, 2.6, 3.3, 3.9, 4.4, 4.8, 5.1, 5.4, 5.65, 5.85, 6.0, 6.15, 6.3, 6.4, 6.5)]

VOICE = [  # when, what the narrator says, how fast
    (PEACE + 1.6, "In a world, of peace.", 1.25),
    (PEACE + 5.6, "One tree, stands alone.", 1.25),
    (FOREST + 1.2, "But this year.", 1.2),
    (FOREST + 4.0, "Everyone, is on the naughty list.", 1.15),
    (FACE + .5, "He made a list.", 1.15),
    (FACE + 2.3, "He checked it, twice.", 1.15),
    (FACE + 4.2, "He reloaded.", 1.2),
    (HUSH + .5, "This Christmas.", 1.2),
    (HUSH + 2.3, "Not a creature, will be stirring.", 1.05),
    (TITLE + .9, "Tahppo, yoloo.", 1.3),
    (CARD + 2.6, "Now, on a couch near you.", 1.1),
]
