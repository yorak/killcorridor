#!/usr/bin/env python3
"""Records takes of the narrator's lines with Chatterbox (MIT licence): voice.py MODELDIR OUTDIR [TAKES]

Needs chatterbox-tts and the files of huggingface.co/ResembleAI/chatterbox; a take costs a minute
without a graphics card. The deep voice is nobody's: the model's own stock voice, played slower, is
the reference it then speaks after. Whole passages are recorded, as single words come out garbled,
and words in capitals make it stutter. voice/ holds the chosen takes, cut into lines at the pauses.
"""
import pathlib, sys
import librosa, numpy as np, torch, torchaudio
from chatterbox.mtl_tts import ChatterboxMultilingualTTS
from chatterbox.tts import ChatterboxTTS

PASSAGES = {  # what, how intense
    "peace": ("In a world... of peace... One tree... stands alone.", .6),
    "naughty": ("But this year... everyone... is on the naughty list!", 1.0),
    "reloaded": ("He made a list. He checked it... twice. And then... he reloaded!", .95),
    "stirring": ("This Christmas... not a creature... will be stirring.", .8),
    "couch": ("Now... on a couch... near you.", .65),
}
MODEL, OUT = pathlib.Path(sys.argv[1]), pathlib.Path(sys.argv[2])
OUT.mkdir(parents=True, exist_ok=True)


def lower(wav, sr, k, name):
    """Plays wav at speed k, to be the next reference."""
    a = librosa.resample(wav[0].numpy(), orig_sr=int(sr * k), target_sr=sr)
    torchaudio.save(str(OUT / name), torch.tensor(a / np.abs(a).max() * .9)[None], sr)
    return str(OUT / name)


m = ChatterboxTTS.from_local(MODEL, "cpu")
torch.manual_seed(1)
stock = m.generate("In a world where every winter night was silent, one old man kept watch over the snow. Nobody knew his name.", exaggeration=.6, cfg_weight=.4)
low = lower(stock, m.sr, .76, "low.wav")
deep = lower(m.generate("One tree stands alone. Not a creature will be stirring. Now, on a couch near you.", audio_prompt_path=low, exaggeration=.7, cfg_weight=.35), m.sr, .9, "deep.wav")
for i in range(int(sys.argv[3]) if len(sys.argv) > 3 else 4):
    for name, (text, how) in PASSAGES.items():
        torch.manual_seed(i * 31 + 5)
        torchaudio.save(str(OUT / f"{name}_{i}.wav"), m.generate(text, audio_prompt_path=deep, exaggeration=how + .1 * (i % 3 - 1), cfg_weight=(.2, .3)[i % 2]), m.sr)
del m
load = torch.load
torch.load = lambda *a, **k: load(*a, **{**k, "map_location": "cpu"})
m = ChatterboxMultilingualTTS.from_local(MODEL, torch.device("cpu"))
for i in range(4):  # the name in Finnish, first in the sentence, where the voice is strong
    torch.manual_seed(240 + i)
    torchaudio.save(str(OUT / f"title_{i}.wav"), m.generate("Tappojoulu on täällä taas!", language_id="fi", audio_prompt_path=low, exaggeration=.8, cfg_weight=.4), m.sr)
