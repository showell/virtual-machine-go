# vm.html — Cook-Levin VM simulator UI

Single-computer browser step-through for the 6-instruction VM
in this repo. Current design is the result of a multi-hour
design study (2026-04-16/17) with Steve Howell as lab rat.

## Running it

```
cd /home/steve/showell_repos/virtual-machine-go/ui
python3 -m http.server 8787
```

Browse: **http://localhost:8787/vm.html**

The Go binary does not serve this; the file is served
standalone via Python SimpleHTTPServer. WSL2 port-forwards
localhost, so the URL works in a Windows browser.

## Current design (milestone ui/06-color-pass)

Vertical stack, top to bottom:

1. **Register** (hardware-style dark display) — the
   protagonist. Pulses amber on each step.
2. **Transcript** — history log growing downward. New line
   slides in on each step.
3. **Program tape** — clipped viewport, slides up each step
   so the next instruction arrives at a fixed head position.
   Finished instructions scroll out the top.

Clicking the highlighted instruction in the tape triggers:
the op animates as a label docking beside the register; the
register pulses; the tape slides up; a new transcript line
appears.

The three elements are arranged vertically in temporal order:
past (outcome) → present (just-happened) → future (pending).
Reading downward reads the causal chain.

## Why this design (narrative)

Read the essay: `~/showell_repos/angry-gopher/showell/
claude_writings/phase_not_motion.md`.

Three lessons came out of the iteration, each filed as a
memory in `~/.claude/projects/-home-steve-showell-repos-angry-
gopher/memory/`:

- `feedback_mutable_state_star.md` — the register is the
  protagonist; must be visible and reactive.
- `feedback_temporal_axis_bridge.md` — vertical axis reads as
  time's arrow; action-at-a-distance resolves along it.
- `feedback_proxy_vs_real_constraint.md` — "reduce click
  distance" was a proxy for "phase-change with preserved
  identity"; the softer constraint admitted better designs.

## Git tags marking the iteration

```
ui/01-star-appears          f4ccccc  register becomes protagonist
ui/02-dock-beside           041d2f0  op travels to register without overlap
ui/03-tape-consumed         2dbbf86  Turing tape slides; history clips
ui/04-transcript-between    d4a18e1  transcript between register and tape
ui/05-single-pane-baseline  18413f6  winning design promoted from Pane C
ui/06-color-pass            (pending) compaction + green button + slate register
```

`git tag -n` shows the full annotated messages. Each tag
points to a commit that was a working, side-by-side variant
page at that iteration step. `git show <tag>` to replay.

## Extending

If you add a new design variation:
1. Check out the current baseline (tag `ui/04-transcript-between` or
   later if more tags have been added).
2. For A/B/C variants, put them in a single `vm.html`
   side-by-side with neutral labels ("Pane A/B/C" or "Variant
   1/2"). Don't tell the user what each change targets — let
   them react as a lab rat.
3. Commit the variant page as a milestone.
4. Commit the winner's promoted design as the next milestone.
5. Tag the latter with a short descriptive slug:
   `git tag -a ui/NN-<slug> <sha> -m "what and why"`.
