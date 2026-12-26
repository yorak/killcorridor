#!/usr/bin/env python3
"""Plots tools/quality/history.json as release/quality.png. Needs matplotlib."""
import json, os
import matplotlib
matplotlib.use("Agg")
import matplotlib.pyplot as plt

here = os.path.dirname(os.path.abspath(__file__))
d = json.load(open(here + "/history.json"))
INK, SOFT, GRID = "#191919", "#666666", "#e6e6e6"
C = ["#257de0", "#f47230", "#00b894"]
plt.rcParams.update({"font.family": "DejaVu Sans", "font.size": 10, "text.color": INK, "axes.edgecolor": GRID,
    "xtick.color": SOFT, "ytick.color": SOFT, "axes.spines.top": False, "axes.spines.right": False})
st = d["stages"]
x = list(range(len(st)))
crit = list(st[0]["criteria"])
fig = plt.figure(figsize=(15, 13), dpi=130)
gs = fig.add_gridspec(5, 5, height_ratios=[1.9, 1, 1, 1, 1.25], hspace=.62, wspace=.28, top=.925, bottom=.045, left=.045, right=.985)
fig.text(.045, .972, "Tappojoulu: how the quality measures developed", size=17, weight="bold")
fig.text(.045, .951, d["note"], size=10, color=SOFT)

ax = fig.add_subplot(gs[0, :3])
for k, name, c in (("genre", "Run-and-gun half", C[1]), ("score", "Score", C[0]), ("paper", "Browne & Maire half", C[2])):
    y, e = [s[k] for s in st], [s[k + "_se"] for s in st]
    ax.fill_between(x, [a - b for a, b in zip(y, e)], [a + b for a, b in zip(y, e)], color=c, alpha=.14, lw=0)
    ax.plot(x, y, color=c, lw=2, marker="o", ms=7, mec="white", mew=1.5)
    ax.text(x[-1] + .18, y[-1], f"{name}\n{y[-1]:.3f}", va="center", size=9.5)
    ax.text(x[0], y[0] + .025, f"{y[0]:.3f}", ha="center", size=9, color=SOFT)
ax.set_xlim(-.4, len(st) + .9)
ax.set_title("Combined score (band: ±1 standard error)", loc="left", size=11, weight="bold")
key = fig.add_subplot(gs[0, 3:]); key.axis("off")
key.set_title("Stages", loc="left", size=11, weight="bold")
for i, s in enumerate(st):
    key.text(.0, .95 - i * .1, str(i), weight="bold", transform=key.transAxes, va="center")
    key.text(.06, .95 - i * .1, s["name"], transform=key.transAxes, va="center")
axes = [ax]
for n, k in enumerate(crit):
    a = fig.add_subplot(gs[1 + n // 5, n % 5]); axes.append(a)
    y = [s["criteria"][k] for s in st]
    a.plot(x, y, color=C[2] if n < 7 else C[1], lw=2, marker="o", ms=4.5, mec="white", mew=.8)
    m = max(max(y) - min(y), .1)
    a.set_ylim(min(y) - .25 * m, max(y) + .35 * m)
    for i in (0, len(y) - 1):
        a.text(i, y[i] + .09 * m, f"{y[i]:.2f}", ha="center", size=8.5)
    a.set_title(k, loc="left", size=10, weight="bold")
for n, c, t in ((0, C[2], "Browne & Maire (7)"), (1, C[1], "Run-and-gun (6)")):
    a = fig.add_subplot(gs[3, 3 + n]); a.axis("off")
    a.plot([.02, .14], [.6, .6], color=c, lw=2, marker="o", ms=5, transform=a.transAxes)
    a.text(.2, .6, t, transform=a.transAxes, va="center")
    if n == 0:
        a.text(.02, .25, "Each panel has its own scale.", transform=a.transAxes, color=SOFT, size=9)
for a in axes:
    a.set_xticks(x); a.grid(axis="y", color=GRID, lw=.8); a.set_axisbelow(True); a.tick_params(length=0)
for n, s in enumerate(d["strategies"]):
    a = fig.add_subplot(gs[4, n:n + 1])
    names = list(s["nights"]); v = [s["nights"][k][0] for k in names]; e = [s["nights"][k][1] for k in names]
    yy = range(len(names))
    a.barh(yy, v, color=C[0], height=.62, xerr=e, error_kw={"ecolor": SOFT, "lw": 1})
    for i, q in enumerate(v):
        a.text(q + e[i] + max(v) * .03, i, f"{q:.1f}", va="center", size=9)
    a.set_yticks(list(yy), names if n == 0 else [""] * len(names)); a.invert_yaxis()
    a.set_xlim(0, max(b + c for b, c in zip(v, e)) * 1.22); a.set_xticks([]); a.spines["bottom"].set_visible(False)
    a.tick_params(length=0); a.set_title(f"Nights lasted, stage {s['stage']}", loc="left", size=10, weight="bold")
    if n == 0:
        for t in a.get_yticklabels(): t.set(color=INK, size=8, ha="left"); t.set_position((0, 0))
        a.tick_params(axis="y", pad=62); b = a.get_position(); a.set_position([b.x0 + .065, b.y0, b.width - .055, b.height])
a = fig.add_subplot(gs[4, 4]); a.axis("off")
a.text(0, 1, d["strategy_note"], transform=a.transAxes, va="top", size=9, color=SOFT, linespacing=1.5)
fig.savefig(here + "/../../release/quality.png", facecolor="white")
