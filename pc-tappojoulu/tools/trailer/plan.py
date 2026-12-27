"""When everything happens, in seconds. The score, the pictures and the voice all read it from here."""
BAR = 1.2  # three beats of the carol
RATING, STUDIO, PEACE, OUTAGE = 0.0, 3.0, 5.6, 15.4
FOREST = OUTAGE + 3.2
EVERYONE, NAUGHTY = FOREST + 3.6, FOREST + 5.5
ROAR = FOREST + 8.4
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
