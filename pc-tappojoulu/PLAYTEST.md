# Playtests

## 1. First players, December 2026

Before version 1.1, on Windows 11. Xbox and PS3 pads, some wired and some wireless, and one player on the keyboard.

| Round | Players | Got to |
|---|---|---|
| 1 | 2 | Night 4, as far as remembered |
| 2 | 4 | Night 6 |

The frame rate seemed fine, but the picture stuttered often. The reason is not known.

| What they said | In 1.1 |
|---|---|
| The day is too long | At most 90 s instead of 132 s, the first one 125 s instead of 211 s |
| Walls should come before spikes | Dig, walls, spikes, lights, presents |
| Weapons should shoot while the presents are opened | They do, also at friends |
| Filling a lake or a pit with snow does not work | It does at any stage of the day, also without a shovel. Before, water could not be filled at all, and a pit only with a loaded shovel in the first stage |
| More weapons to carry, both guns and melee | One of each kind instead of two per hand |

**Compared with the bots:** in teams of four with a building plan, average bots last 4.5–5 nights in 1.1 and experts a
little over 8. Night 6 is between them, so the difficulty was left alone.

**And a mecha that walks.** "It is like it floats." The body no longer slides with inertia of its own: it is carried by steps of 18 px, 26 ticks each,
over a foot that does not move. It is slower for that (0.7 px a tick on average, a Santa does 1.1), and yet as useful to bots: one at every dusk is
worth 4.6 nights to an average pair (24 games, ±0.3). Waves as before: average bots last 4.7 to 5.8 nights, experts 6.3 to 8.1, for 1 to 6 Santas.

**To find out next time**

- Are the days too short now?
- Is it clumsy to change weapons with many of them?
- Is it too easy to hit friends while the presents are out?
- When does it stutter: at explosions, with a large horde, or at random? Does `-quality 2` help? Which graphics card?
- Did the PS3 pads get the right button names? On Windows their driver may present them as Xbox pads.
- Not noted this time: sound.
- Not tried yet: several couches over the network.

## 2. December 2026

Number of players, nights reached and hardware were not noted.

| What they said | Changed |
|---|---|
| The gate gets too crowded in the first nights: mountains around it, a trench dug right up to it, and the monsters crawl and pile up | Santas get sick within five cells of a gate, so nobody digs or builds there. A jammed horde tramples its way over the mountains, the ones at the edge too |

Seen afterwards: the landing sleigh filled pits and broke the spikes in them. It now glides over both.

**Why it happened:** a pit takes a monster eight times longer than snow. With a trench up to the gate only 3 monsters of the first
night of four players came out in 20 s, against 33 without. Trampling did not help, because it took five monsters in a square of
3 x 3 cells, and a trench between rocks never holds that many.

**Now:** with the longest trench that can still be dug, 25-30 of 37 get out in 30 s, against 12 without the climbing. Three to
five are trampled. Pits are as slow as before.

**Compared with the bots:** nights that four players last in 24 worlds, before and now, for the castle, the ambush and the long
walls: average bots 4.6, 4.7, 4.7 and 4.2, 4.8, 4.4; experts 8.2, 8.5, 8.7 and 7.5, 8.0, 8.5. Each has a standard error of 0.3-0.5,
so it may have become a little harder for experts, but that is not certain.

**Rows of walls against climbers:** nobody is trapped between them. A lone monster chews through a palisade in under half a minute, and
a pistol reaches it through at least three rows, though not through rock. Bots' worlds with rings of walls showed two older ways to
stall a night, both gone: monsters that paced for ever before a lit spruce behind a wall, and an elf that met another monster head-on
in a narrow alley. Since then none was left in 500 fortresses with 12 monsters each.

**To find out next time**

- Is the ring round the gates understood without being told?
- Is five cells too much where the gate is close to the tree?
- Are the climbers noticed in time?

## 3. January 2027, version 1.2

| What they said | Changed |
|---|---|
| The zone that makes Santas sick is too large | Two and a half cells instead of five, and it glows green day and night |
| What one holds disappears when Santa brings the next goods | It stays until it is placed or night falls |

**Compared with the bots:** nights that four players last in 40 worlds with the castle, before and now: average bots 4.4 and 4.4,
experts 7.6 and 8.2, each with a standard error of 0.2-0.4.

## 4. January 2027, version 1.3, one player

| What they said | Changed |
|---|---|
| Spikes kill everybody | One set takes 3 of a monster's health instead of 24 and never kills anybody unhurt. It wears out after 12 stabs instead of 20. One player gets 4 sets a day instead of 8, two get 6 instead of 8, four still get 10 |
| Bodies burst into a cloud of gore on the spikes | They stay there in one piece and bleed |

**Why it happened:** waves grow with the number of players, but the sleigh had nearly as many spikes for one as for four. In a lane that
nobody could leave, a single set killed the whole wave of the first two nights and 80% of the third without a shot. The smaller sick zone
made such lanes right at the gate easier. The bots never showed it, because they were only compared in teams of four and seldom build such a lane.

**Now**, in the same lane without a shot: one set kills nobody, and all four of a day kill 47% of the third wave, 17% of the fifth and 19% of
the seventh. The rest arrive wounded.

**Compared with the bots:** nights that one player lasts in 48 worlds, before and now, on average over the five plans: beginners 2.3 and 2.3,
average bots 4.2 and 3.6, experts 5.8 and 4.8. With guns only it is 1.8, 2.7 and 3.7 as before, so building still pays. Teams of four last
about as long as before. `go run ./tools/playtest -brief -players 1` shows this, with the share of kills by spikes.

**Asked for afterwards:** spikes hold monsters half as long again as a pit, the stabbed limp (a quarter slower for each stab, down to half
speed), and every body on the spikes halves what they do to the next monster; the third one covers them. In the lane above all four
sets of a day now kill 33%, 13% and 7% of waves 3, 5 and 7. One player's nights did not change: 2.3, 3.7 and 4.9 over the same worlds.

**Then:** the bodies stay from night to night, until a Santa next to them hacks them to pieces with the shovel, a blow for each. The bots do
some of that while they dig. One player's nights are still the same: 2.3, 3.6 and 5.0. So are those of four: 2.2, 4.0 and 8.0 in castles.

## 5. January 2027, version 1.4

| What they said | Changed |
|---|---|
| The next wave should not depend on how the last night went | That rule is gone. The number of monsters is a fixed table by night and number of Santas, `Waves` in `sim/rules.go` |
| Candy canes that heal are a complexity nobody needs | Gone. The morning heals everybody fully, the dead as well, instead of by 40 hp |
| Another danger: a pack of reindeer | A stampede from night 2, two from night 7 |

**How the table was chosen:** bots should last equally long in teams of any size. Nights in 40 worlds per number, over the five plans, with the
reindeer. The standard error is 0.1-0.4:

| Santas | Beginners build / guns only | Average build / guns only | Experts build / guns only |
|---|---|---|---|
| 1 | 2.5 / 2.2 | 5.1 / 3.5 | 6.3 / 4.8 |
| 2 | 3.4 / 3.0 | 5.6 / 4.6 | 6.7 / 5.7 |
| 3 | 3.4 / 3.6 | 6.3 / 5.1 | 7.8 / 6.8 |
| 4 | 3.0 / 3.3 | 5.3 / 5.6 | 7.8 / 7.1 |
| 5 | 2.9 / 3.2 | 5.8 / 5.9 | 8.2 / 7.5 |
| 6 | 3.0 / 2.9 | 5.2 / 5.6 | 7.8 / 7.9 |

Building pays for one to three Santas, and for more only if they are experts, and then little.

**To find out next time**

- Are three seconds enough to get out of the way of the reindeer, and is it clear where they will come?
- Is building worth it with four players?

**Then: more weapons, armor and a mecha.** Six new weapons, five tiers of them, four kinds of armor, and an exosuit for each Santa. Presents
depend on the night only.

- **A fault found on the way:** holding the trigger fired every gun but the pistol and the rifle until it was empty, without reloading. Now they
  need it too.
- **What each is worth:** `go run ./tools/arsenal` gives one to everybody at every dusk, as good as new. Extra nights for two average bots
  that only shoot, in 32 worlds, standard error 0.4-0.6: angry geese 3.1, mecha 3.1, black hole globe 2.3, B.F.G. 1.8, spark lights 1.6, saw blades 1.5,
  railgun and chainsaw 1.1, and everything else under 1. The geese aim for the bots, people will gain less from them.
  Armor below the mecha gives 0-0.3: most games end with the tree, not with the Santas.
- **The first try was wrong:** the B.F.G. and the globe cost bots a night, because they stood there with them, waiting for the monsters to get
  far enough away. Now bots change guns in time.
- **The waves** grow faster from night to night, by about half, for the better guns. With the old ones expert bots lasted 10-13 nights.

Nights in 40 worlds per number, standard error 0.2-0.7:

| Santas | Beginners build | Average build / guns only | Experts build / guns only |
|---|---|---|---|
| 1 | 3.2* | 5.6 / 3.5 | 9.1 / 7.0 |
| 2 | 3.4 | 7.0 / 5.2 | 9.9 / 7.4 |
| 3 | 3.3 | 7.2 / 6.2 | 10.0 / 9.9 |
| 4 | 2.9 | 6.5 / 6.3 | 10.7 / 10.7 |
| 5 | 3.0 | 6.1 / 7.2 | 11.4 / 11.0 |
| 6 | 2.9 | 6.7 / 7.5 | 11.1 / 11.8 |

\* with one monster more in every wave than there is now.

**To find out next time:** with four or more Santas building is not worth it for bots. Is it for people?

**Then: simpler.**

| What they said | Changed |
|---|---|
| Armor complicates more than it solves | Gone, all of it but the mecha |
| The mecha should be an event | Santa drops one before every fifth night, for whoever gets in. Limited fuel, a minigun, a chainsaw and seeking missiles. The horde goes for it when it stands empty, and it blows up when it breaks |
| Back to one extra gun and one extra melee weapon | The pistol and the teeth, and one found weapon beside each. □ swaps the one in hand for the one on the ground, and the game says for which |
| Drop the candy hook and the geese | Gone |
| New: a sock, an oven with gingerbread men, New Year fireworks from the B.F.G., saw blades that get stuck instead of coming back | In. The gingerbread men should help without winning the night alone |

**What each is worth:** extra nights for two average bots that only shoot and get it at every dusk, in 24 worlds, standard error 0.15-0.3: mecha 5.7, B.F.G. 2.8,
railgun 2.5, spark lights and saw blades 2.4, gingerbread oven 2.1, rifle 1.9, black hole globe 1.6, minigun 1.0, and everything else under 1. With three gingerbread
men in a batch the oven was stronger than all other guns, so it bakes two. The mecha really comes only every fifth night. Bots cannot tell how good the shotgun, the flamethrower and the
melee weapons are in human hands: they keep their distance.

**A fault of the bots found on film:** they climbed in and out of the mecha all the time, so the first numbers were too low. With that put right a
single expert lasted 11 nights. Waves now grow by 4 a night instead of 3 for one Santa, and by 20 instead of 17 for two.

**How long they last** now, average / expert bots in 20-40 worlds, standard error 0.2-0.6:

| Santas | Build | Guns only |
|---|---|---|
| 1 | 4.9 / 7.4 | 3.1 / 6.4 |
| 2 | 5.8 / 7.3 | 4.8 / 7.2 |
| 3 | 6.0 / 7.6 | 5.8 / 8.2 |
| 4 | 4.9 / 8.2 | 5.9 / 7.7 |
| 5 | 5.3 / 7.7 | 6.2 / 8.5 |
| 6 | 5.1 / 7.6 | 5.8 / 8.5 |

**Then: a mecha with mass.** "The immediate switches do not really do it for me." It now has inertia in legs and torso, which turn separately, and runs
monsters over at speed. One at every dusk is now worth 4.6 nights to a pair of average bots, 5.7 before (24 games, ±0.2), so the weight costs them a
little. The waves stay as they were: average bots last 4.7 to 5.6 nights and experts 6.9 to 8.0 for 1 to 6 Santas (20 games each, ±0.3-0.7).

**To find out next time**

- Is the mecha too clumsy among friends and walls?
- Is the swap understood without being told, and does it get in the way of throwing baubles?
- Does the fuel of the mecha last long enough to be fun?
