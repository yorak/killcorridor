#!/usr/bin/env python3
"""Records and cuts the narrator's lines with Chatterbox: voice.py MODELDIR DEEP.wav TAKESDIR OUTDIR

DEEP.wav is the reference that pc-tappojoulu/tools/trailer/voice.py makes, which also tells what is needed.
Takes already in TAKESDIR are kept. The seeds and the cuts below gave the lines in voice/; another
computer or version may speak otherwise, and then the cuts have to be found again.
"""
import pathlib, sys
import numpy as np
import soundfile as sf

PASSAGES = {  # take: what, how intense. The number is the take's: it sets the seed
    "car_0": ("In a world... where computer memory costs more... than a car...", .6),
    "took_0": ("The machines... took it all.", .75),
    "stuck_0": ("Can't afford to upgrade? Stuck... on a Commodore sixty four?", .8),
    "good_0": ("Good. Very good.", .8),
    "forest_1": ("Breathtaking forests! Terrifying monsters! Hardened heroes!", 1.0),
    "cast_0": ("And a cast... of a thousand characters!", .95),
    "fills_0": ("Your imagination... fills in the details.", .65),
    "two_1": ("Two players. Two joysticks. One friendship.", .85),
    "coll_1": ("And for the collector... Sealed. Graded. Never played. Never loved.", .6),
    "end_0": ("For the computer... you can still afford.", .7),
    "talk_0": ("With real elfish... Finnish talk!", .8),
    "land_1": ("From the land of Santa...", .8),
}
LINES = {  # line: (take, from, to, where in the line), seconds; then the fades in and out, samples
    "car": ([("car_0", 0, 5.6, 0)], 200, 900),
    "the_machines": ([("took_0", 0, 1.48, 0)], 120, 900),
    "took": ([("took_0", 1.56, 2.62, 0)], 120, 900),
    "stuck": ([("stuck_0", 0, 4.52, 0)], 200, 900),
    "good": ([("good_0", 0, .62, 0)], 200, 900),
    "elfish": ([("talk_0", 0, 1.36, 0)], 150, 700),
    "finnish": ([("talk_0", 1.36, 2.56, 0)], 150, 700),
    "santa": ([("land_1", 0, 1.72, 0)], 150, 700),
    "joulupukki": ([("joulu_2", .7, 1.95, 0)], 150, 700),
    "forests": ([("forest_1", 0, 1.66, 0)], 200, 900),
    "monsters": ([("forest_1", 1.74, 3.33, 0)], 200, 900),
    "heroes": ([("forest_1", 3.36, 4.68, 0)], 200, 900),
    "cast": ([("cast_0", 0, 3.52, 0)], 200, 900),
    "fills": ([("fills_0", 0, 3.88, 0)], 200, 900),
    "two": ([("two_1", 0, 3.68, 0)], 200, 900),
    "collector": ([("coll_1", 0, 2.3, 0), ("coll_1", 3.74, 4.3, 2.74), ("coll_1", 4.48, 5.32, 3.85), ("coll_1", 5.36, 6.2, 5.05)], 200, 900),
    "afford": ([("end_0", 0, 3.48, 0)], 200, 900),
}


def record(model, deep, takes):
    todo = [n for n in PASSAGES if not (takes / f"{n}.wav").exists()]
    if todo:
        import torch, torchaudio
        from chatterbox.tts import ChatterboxTTS
        m = ChatterboxTTS.from_local(model, "cpu")
        for name in todo:
            (text, how), i = PASSAGES[name], int(name[-1])
            torch.manual_seed(i * 31 + 5)
            torchaudio.save(str(takes / f"{name}.wav"), m.generate(text, audio_prompt_path=deep, exaggeration=how + .1 * (i % 3 - 1), cfg_weight=(.2, .3)[i % 2]), m.sr)
        del m
    if not (takes / "joulu_2.wav").exists():  # his name from the model that speaks Finnish
        import torch, torchaudio
        from chatterbox.mtl_tts import ChatterboxMultilingualTTS
        load = torch.load
        torch.load = lambda *a, **k: load(*a, **{**k, "map_location": "cpu"})
        m = ChatterboxMultilingualTTS.from_local(model, torch.device("cpu"))
        torch.manual_seed(242)
        torchaudio.save(str(takes / "joulu_2.wav"), m.generate("Joulupukki!", language_id="fi", audio_prompt_path=deep, exaggeration=.8, cfg_weight=.4), m.sr)


def cut(takes, out):
    for name, (parts, a, b) in LINES.items():
        line, end = np.zeros(24000 * 8, np.float32), 0
        for take, start, stop, at in parts:
            x, sr = sf.read(takes / f"{take}.wav")
            assert sr == 24000
            x = x[int(start * sr):int(stop * sr)].astype(np.float32)
            x[:a] *= np.linspace(0, 1, a)
            x[-b:] *= np.linspace(1, 0, b)
            i = int(at * sr)
            line[i:i + len(x)] += x
            end = i + len(x)
        line = line[:end]
        sf.write(out / f"{name}.wav", line / np.abs(line).max() * .9, 24000, subtype="PCM_16")


if __name__ == "__main__":
    model, deep, takes, out = map(pathlib.Path, sys.argv[1:5])
    takes.mkdir(parents=True, exist_ok=True)
    out.mkdir(parents=True, exist_ok=True)
    record(model, str(deep), takes)
    cut(takes, out)
