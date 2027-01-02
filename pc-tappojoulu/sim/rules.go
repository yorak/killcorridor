package sim

// Rules are the numbers of the core loop that tools/quality measures and tunes.
type Rules struct {
	Horde      float64 // factor on all of Waves, for trials
	Crowd      float64 // how much faster the monsters come and stronger the tree is with each extra player, relative to the first
	SpawnGap   float64 // stretches the time between two monsters
	DigT       float64 // seconds each stage of the day lasts at most
	SpikeT     float64
	WallT      float64
	LightT     float64
	GiftT      float64
	Day1       float64 // the first two days are this many times longer
	Day2       float64
	Night1     float64 // how fast the monsters come in the first night, relative to later ones, and in the second
	Night2     float64
	Crates     float64 // bundles per sleigh, on top of the ones that scale with players
	Spikes     float64 // sets per sleigh: twice this and the number of players
	Parcels    float64
	SpikeBite  float64 // damage to a monster stepping on spikes; one set alone kills nobody who is unhurt
	BossHealth float64 // relative
	Rush       float64 // the last third of a wave comes this much faster, 0..1
	Punch      float64 // 1: bullets go through crates, splintering them, and over the one right in front
	PitCost    float64 // how far monsters go round a pit, in cells (1: they do not see it)
	PitHold    float64 // how many times slower they are inside
	PitWound   float64 // bullets and blasts hurt this much more down there
	Pace       float64 // speed of the monsters
	Bite       float64 // how hard they hit
	Tough      float64 // how much health they gain a night, relative to the first
	GunHeat    float64 // per shot; the gun jams at 100
	BurnHurt   float64 // damage a burning Santa takes, four times a second
	TreeHP     float64 // of the Christmas tree the horde is after, before the crowd factor; 0 for no tree
	TreeMend   float64 // share of it that grows back at dawn
	TreeCrate  float64 // what a crate nailed to it repairs
	GiftCost   float64 // how far monsters go round a parcel, in cells (1: they cannot resist a present)
	Blast      float64 // damage of an explosion to a monster
	Herd       float64 // how faithfully the horde keeps to the route marked by day, 0..1
	CrateTough float64 // crates take this many times the C64 beating
	CrateBlast float64 // what an explosion does to a crate of 60, before CrateTough
	Thorns     float64 // what a Santa suffers on spikes, before Mishap
	Hooves     float64 // what a Santa suffers from a reindeer running over him, before Mishap; 0: no stampedes
	Trample    float64 // what a monster does
	Mishap     float64 // factor on what Santas suffer from each other, fire and spikes
	MineReach  float64 // blast radius of a parcel that was put in place, in cells; a loose one has 2
	CrateCost  float64 // how far monsters go round a crate rather than chew through it, in cells
	MineBite   float64 // blast damage of a placed parcel, relative to Blast
	Lure       float64 // from how far monsters gather round a parcel being unwrapped, in cells; 0: they just break it
	Unwrap     float64 // seconds that takes
	Splinter   float64 // everything hurts a monster this much more while it is busy with a crate
	Spruces    float64 // 1: explosives are strings of lights, and only go on a spruce; 0: parcels to put anywhere
	Glow       float64 // from how far a lit spruce draws monsters, in cells
	Heap       float64 // this many monsters jammed at a rock or a palisade trample some of their own and climb over; 0: never
	Jam        float64 // seconds in a queue or in pits after which three or more trample their way up the mountain beside it; 0: never
	Gate       float64 // how close to a gate Santas can go before they get sick, in cells; 0: all the way
	Climb      float64 // seconds it takes to get up on a rock; a third of that over trampled bodies; 0: they cannot
	RockCost   float64 // how far they go round a rock rather than climb it, in cells
	Reload     float64 // 1: guns have magazines, to be reloaded by hand; 0: they overheat
	Stray      float64 // how far apart those ways are
	SpikeHold  float64 // how much longer a pit with spikes holds a monster than one without
	Limp       float64 // share of its speed that each stab costs a monster for good, down to half of it
	Stakes     float64 // how many monsters a set of spikes takes; 0: 10
	Damp       float64 // seconds a crate burns before it goes out, a third gone; 0: until it is gone
	Fan        float64 // on how many different ways the horde spreads over open ground; only walls bring them together
	Presents   float64 // 1: Santas start with a pistol and the sleigh brings guns in big presents; 0: endless rifles
	LastStand  float64 // seconds of rage for the last Santa standing, once a night
}

// Waves tells how many monsters come in the first night, and how many more in each later one, for 1-6 Santas.
// That is all there is to it: how well a night went does not change the next. README.md tells how far bots get.
var Waves = [MaxPlayers]struct{ First, More int }{{4, 3}, {15, 17}, {26, 33}, {36, 48}, {45, 57}, {53, 66}}

// Baseline is the rule set before any tuning, for comparison: no tree, and about as small waves as it had.
var Baseline = Rules{
	Horde: 0.4, Crowd: 0.45, SpawnGap: 1.2,
	DigT: 30, SpikeT: 30, WallT: 45, LightT: 25, GiftT: 25, Day1: 1.6, Day2: 1.3, Night1: 0.35, Night2: 0.6,
	Crates: 3, Spikes: 1, Parcels: 3, SpikeBite: 4, BossHealth: 1,
	PitCost: 3, PitHold: 2, PitWound: 1,
	Pace: 1, Bite: 1, GunHeat: 13, BurnHurt: 2,
	GiftCost: 7, CrateTough: 1, CrateCost: 14, MineReach: 2, Mishap: 1, Thorns: 34, CrateBlast: 70, Blast: 10,
	TreeMend: 0.25, TreeCrate: 40, MineBite: 1, Splinter: 1,
}

// Default is what New plays by; README.md tells how it was arrived at.
var Default = Rules{
	Horde: 1, Crowd: 1.9, SpawnGap: 0.8, DigT: 18, SpikeT: 14, WallT: 28, LightT: 13, GiftT: 15, Day1: 1.4, Day2: 1.2, Night1: 0.25, Night2: 0.5,
	Crates: 3, Spikes: 1, Parcels: 4, SpikeBite: 3, BossHealth: 1, Punch: 1, PitCost: 4,
	PitHold: 8, PitWound: 1, Pace: 1.4, Bite: 4, Tough: 0.08, GunHeat: 24, BurnHurt: 0.6, TreeHP: 700,
	TreeMend: 0.1, TreeCrate: 50, GiftCost: 1, Blast: 10, Herd: 0.9, CrateTough: 80,
	CrateBlast: 1200, Mishap: 0.25, Thorns: 25, Hooves: 70, Trample: 3, MineReach: 4, CrateCost: 80, LastStand: 6,
	MineBite: 4, Splinter: 1, Lure: 12, Unwrap: 4, Fan: 5, Stray: 2.5, SpikeHold: 1.5, Limp: 0.25, Stakes: 12, Damp: 5, Heap: 5, Jam: 6, Gate: 2.5, Climb: 4, RockCost: 60, Reload: 1, Presents: 1, Spruces: 1, Glow: 7,
}
