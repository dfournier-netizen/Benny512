# Benny512 — Session Handoff (current state)

**Last updated:** 2026-12-15 22:32:22 -0500

This file says what is true now. It is overwritten in place. Work in flight gets
a short "Current delta" section at the top, removed once it is merged and
folded into the sections below.

## Current delta — G4a GDTF Share names (`feat/gdtf-g4a-names`, on `docs/handoff-current-state`)

G4 bench sync read back from the laptop (2026-12-15 22:32:22 -0500): the first real sync (2026-11-18 21:57 -0500) downloaded 198 ACME files, all readable, labels right, then stopped part-way through ACME (Benny512 probably closed; no sync.json written, so the laptop still uses the built-in defaults). "Robe" and "ChromaQ" match nothing on GDTF Share; "Martin", "Chauvet", "SGM", "Astera" hold few files. Owner round 7: `DefaultManufacturers` follows both spellings and uses Robe Lighting and Chroma-Q (19 names). Proved by `TestDefaultManufacturersMatchGDTFShare` against the real getList names (`internal/gdtfshare/testdata/share-manufacturers_2026-11-19.txt`, names only), failing first; older tests that leaned on "Robe" being a default now use GDTF Share's real "Robe Lighting" or set their list explicitly. **Next:** Dom reruns the sync to completion (about 1,750 files, roughly 45 minutes, on a network that is not the lighting adapter) and reports the result.

## Read this first

1. `CLAUDE.md` (operating rules). Then this file.
2. History is `docs/notes/YYYY-MM.md`, append-only. Do not read a whole month
   file to orient yourself; grep it.
3. The handoff as it stood before this rewrite (90 KB, 852 lines, last updated
   2026-11-18 11:57:33 -0500) is kept verbatim at
   `docs/notes/handoff-archive_2026-11-18.md`. Use it for anything older. Some
   of it is wrong now (see the list in the notes entry of 2026-12-15).
4. When two sources disagree, the newer dated one wins.

## What Benny512 is

Benny512 is Dom Fournier's Windows-hosted, LAN-accessible web instrument for
entertainment-lighting networks. One `benny512.exe` serves a browser UI. It
does Art-Net/ArtRDM, sACN output, RDM discovery and control, packet analysis,
DMX output, patch and reconcile, attribute-level Rig Check, browser-side
MVR/GDTF import, a persistent Fixture Library and a GDTF Share library sync.
It has no external runtime dependencies. RDMnet is not implemented.

The operator is a lighting professional, not a programmer. The instrument is
used in a dark venue, on a tablet, sometimes with gloves. High contrast,
dyslexia-friendly type, keyboard access, never colour alone. The
**Apply-to-confirm** contract holds: anything that changes the wire stages
first and commits on Apply. Identify, the Send/Rig Check faders and the Rig
Check test toggles are the signed-off exceptions.

## State of main

`main` = **v0.4.0** (`d782f9a`, PR #28, GDTF G3c). Tags: v0.1.0 through v0.3.4,
v0.3.3.1 and v0.4.0 (checked with `git ls-remote origin` on 2026-12-15).
The repo is the private GitHub repo `DFournier-netizen/Benny512`.
`.github/workflows/gates.yml` runs every gate on each push and PR. Pushing a
tag makes CI run the gates and publish a Release with the Windows exe and its
SHA-256. `dist/` is gitignored; binaries are never committed. `benny512.exe
--version` prints tag, commit and build time.

Shipped areas, newest first:

- **GDTF library (G1 to G3c).** The app syncs manufacturer and user GDTF files
  from GDTF Share into `%APPDATA%\Benny512\GDTF`, never over the lighting
  network. It reads the RDM block of each file, matches discovered devices
  (`/api/gdtf/match`), and has screens: Settings > GDTF Share and About, Fixture
  library > Add from GDTF library, Devices > GDTF file for this device plus a
  tag on each card. Not yet run against the real GDTF Share (see Waiting on
  Dom). Plan and owner rounds: `docs/plans/gdtf-library-brief_2026-11-17_2101.md`;
  mockup: `docs/design/gdtf-library/`.
- **Arrange and plot positions (M1 to M3, v0.3.x).** Plan positions are exact;
  Grid and Snap are views; toolbar Arrange menu with Scale and Arrange from 3D.
  Decision `docs/decisions/0004-exact-plan-positions-snap-scale.md`.
- **App window (L3).** On Windows the exe opens Edge in app mode with its own
  profile (`cmd/benny512/appwindow.go`). Not checked on Windows yet.
  Notes: `docs/notes/2026-11.md`, entry 2026-11-17 11:34:24.
- **Plot zoom, pan and Rotate (L2).** Continuous zoom with a low floor,
  number-only small tiles, Rotate. Decision
  `docs/decisions/0003-plot-zoom-floor-and-rotate.md`.
- **Console workspace (K1 to K4, v0.3.0).** One-row app header with Show and
  Network nav groups, toolbar with Plan/Compact and Fit, dockable and floating
  Console windows, a Tests tab from 1024 px. Compact removes empty rows and
  columns: `docs/decisions/0002-compact-removes-empty-rows-and-columns.md`.
  Design: `docs/design/console-workspace/`, `docs/design/ui-organization/`.
- **Console-lite.** One output engine (`session.DMXOutputEngine`) emits all
  ArtDmx and sACN. Nothing reaches the rig until the master **ARM** is pressed;
  DISARM and BLACKOUT are always on screen. Art-Net and sACN can run per
  universe, sACN with its own adapter setting. sACN output was
  hardware-verified 2026-10-01. Server-side programmer, groups, presets,
  Console grid and attribute controls, Tests (Rig Check) layer, MIDI encoders,
  themes. Plan: `docs/plans/console-lite.md`; design:
  `docs/design/console-lite/`.
- **Foundations.** RDM discovery and control, nodes, patch and reconcile,
  Rig Check, Rig Walk, analyzer, Fixture Library, show workspaces. The
  silent-fixture fix (RDM-LOG36) is in: a fixture that never answers is paused
  after three strikes and rechecked, so it no longer starves its port. Decision
  `docs/decisions/0001-silence-pauses-a-device-only-with-link-evidence.md`.
  References: `docs/reference/`.

## Work built but NOT on main

Three chunks were built and gate-checked on 2026-11-17 against v0.3.4+M3. They
were delivered only as patch runners to Dom's **desktop** clone
(`C:\Users\dfour\OneDrive\Documents\GitHub\Benny512\`). They were never merged.

- **E2 (`feat/e2-edit-rotate`).** Rotate keeps working in Edit layout (drag and
  arrows follow the hand on screen). Text labels and truss turn to any whole
  degree with an angle box and Turn 90° left/right. Truss turns about its
  centre and keeps its length; stage areas do not turn. A toolbar **Deselect**
  after Select clears the selection and keeps programmer values (word from
  1400 px, icon only below). Known gap: the edit panel's Left/Up/Right/Down
  nudge buttons still move in unturned plan directions while rotated.
- **N1 (`feat/n1-plot-fill`).** The plot fills its grid box with no scrolling
  (layers stacked; Fit uses height and width unless the zoom floor forces
  scrolling). Fit refits when the window, dock or panel size changes. Hand zoom
  stays where put. The Arrange and selection-bar panels float over the plot.
- **N2 (`feat/n2-layer-arrange`).** Fit also picks the layer arrangement
  (stacked, side by side, wrapped) with the largest tiles and least scroll at
  the floor. An empty Unplaced layer is not drawn, except in Edit layout or when
  it is the only layer.

Files on the desktop: `b512-e2-edit-rotate.bat`, `b512-n1-plot-fill.bat`,
`b512-n2-layer-arrange.bat`; patches under `dist\_incoming\e2`, `n1`, `n2`.
Since then main gained G1 to G3c, so all three need rebasing onto v0.4.0 and the
gates re-run. Dom will recover them from the desktop (owner, 2026-12-15).

Also open from that session: a "page jumping" report on the Console. It needs
Dom's short screen recording.

## Owner decisions not yet built

Stated in chat on 2026-11-17 (afternoon) unless noted. They were never written
into the repo before this file.

- **The plot becomes a real resizable window.** It is the first piece of
  Workspaces. Mockup first, owner approval before production.
- **Hotkeys (H1).** This reverses the October "no global shortcuts" choice.
  Custom keybinds for toolbar actions. ARM, DISARM and BLACKOUT are never
  bindable. A starter set is bound by default. Keybinds are saved in the show.
  Single keys and combos are allowed. Keys never fire while typing in a field.
- **Workspaces** (owner wish 2026-11-17, next-work brief P0). grandMA3 or
  Avolites style windows: add, remove, resize, move, more than one of a kind,
  named saved views, pop-out now that the app window exists. Builds on
  `internal/web/static/js/console-windows.js`. Decide early where a view is stored (a
  browser, or the show file). Owner chose on 2026-12-15 that the **Workspaces
  mockup is the next build**, after the pending E2/N1/N2 land.

## Waiting on Dom

- **G4: finish the GDTF bench sync on the laptop** once G4a is merged and
  built: let it run to the end (about 45 minutes) and report what Settings ›
  GDTF Share says (names, waiting downloads, unreadable files). The first run
  (2026-11-18) stopped part-way; see the Current delta. The sandbox cannot
  reach gdtf-share.com.
- **Recover E2/N1/N2 from the desktop** (see above). Owner 2026-12-15: they wait
  for the desktop.
- **L3 app-window check on Windows:** Edge opens in app mode, remembers its
  size, closing it leaves the console running.
- **Bench of M1 to M3 on the real show,** and of v0.3.0 and later UI on the
  laptop.
- **Open 12:** keep or remove `POST /api/patch/reconcile/fix-all` (still routed,
  `handlePatchReconcileFixAll` in `internal/web/patch.go`, button removed).
- **Profile storage size:** a BMFL profile is about 161 KB; a storage strategy
  is an open owner question from C1.
- **Page-jumping screen recording** for the Console (above).
- **Re-import Dom's show GDTFs** so the J1c geometry tree is present.
- GDTF Share: the API page says cached files must be no more than 24 h old;
  owner decision 2 keeps files offline indefinitely. Flagged, not changed.
- The next-work brief's section 2 items (fetch, apply K1 to K4, tag v0.3.0)
  are done: v0.3.0 and later tags exist. Its L1 review-brief step is not
  confirmed either way (unconfirmed).

## Open engineering items

Numbering kept from the old handoff.

- 4: per-port RDM on/off; does Art-Net 4 offer a per-port input-enable route.
  Needs a Wireshark capture of the EN4's own tool. Curiosity-driven.
- 5: scope readback.
- 6: `patch.Entry` has no provenance, so automatic import migration is unsafe.
- 8: server-side min/max normalisation.
- 10: Rig Check sticky bar (check whether K2's toolbar already settles it).
- 11: E1.37-1 PRESET_INFO and POWER_ON_SELF_TEST layouts, some E1.37-2 PIDs,
  the DNS set and ENUM_LABEL are incomplete; `internal/rdm/dimmer.go` layouts
  are all `TODO(hardware)`.
- 12: the fix-all endpoint (see Waiting on Dom).
- 13: Dom may nominate more user-facing PIDs (`internal/params/classification.go`, one each).
- **K5:** engine intensity report and live tiles (intensity bar, SET/TEST tags,
  programmer-colour swatch, running sources on Tests tab). Read-only; output
  must not change. Brief: next-work brief P1.
- **K6 to K8:** W1b screens: Patch, Settings, Devices/Nodes, then Analyzer and
  Rig Walk. Design: `docs/design/ui-organization/`. Brief: P2.
- **ACK_TIMER / QUEUED_MESSAGE (P3):** see the `TODO(bench)` in
  `internal/session/rdmqueued.go`. Needs a CRMX bench pass.
- **Two manuals (P5):** owner's reference and a short guide for techs.
- **Known UI defect 1:** the Unplaced layer scrolls sideways below 1440 px with
  Fit on. N2 hides an EMPTY Unplaced layer; a non-empty one is unverified.
- **Known UI defect 2:** the fixture 103 tile overflows its 15 px top row by
  4 px at 1024 and 1280, clipping "no position". Held until N1/N2 land, because
  they change tile and layout code.
- Advertised-versus-answering report per port ("this port advertises 11
  devices; 3 never answered"). Bounded, high value, not built (from the
  ERA investigation).
- Unused test helpers `c3Dmx` and `countArtDmx`: check whether an assertion
  that should use them is missing (an Art-Net datagram count in the sACN
  isolation tests).

Dropped from the old list because already closed: 1, 2, 3, 7, 9 (git gc is
housekeeping), 14 to 17.

## Bench backlog (hardware only)

1. Latest UI on the laptop with the real show.
2. RDM-LOG36 fix: re-test against the faulty ERA 800 on a real node.
3. E1.37-2 network-configuration controls against a real gateway. This PID
   rewrites a gateway's network config.
4. Universe rework: Nodes tab vs the EN4 faceplate, starting universe 0 and
   non-zero.
5. Pan/tilt invert toggles on a fixture that advertises them (JDC1 advertises
   TILT_INVERT only).
6. EN4 per-port commands, multi-cell phase spacing, wireless mode-label
   traffic, wireless SET settling.
7. Real fixtures acting on one-shot (1 s) commands; a real batten and LED par
   for virtual dimmers.
8. **Martin ERA 800 fault on node 2.11.90.1 port 1** (RDM-LOG29 to LOG36). One
   unit (`4D50:001158FE`, DMX address 1) almost never answers; three UIDs
   (`4D50:0011597E`, `001159BE`, `001159FE`) never answer. Not a Benny512
   defect. Dom's bench step: isolate the unit at address 1 on its own data line
   and discover it. Whether this is closed is unconfirmed; the RDM-LOG36 app fix
   handled the starvation only, and the hardware re-test is still listed open.
   Details: `docs/evidence/analysis/` (ERA-LOG32 to LOG34 and discovery
   analysis) and the 2026-09 notes.

## Tooling and delivery facts

- **Sandbox:** Go is at `/usr/local/go/bin/go`. Every go command needs
  `-buildvcs=false`. Node 22 was used for `node --check`. A browser for render
  proof (2026-12-15): Playwright is a global npm module (`npm root -g`)
  with Chromium under `/opt/pw-browsers/`; `/usr/bin/google-chrome` also exists. Always render-prove on a
  disposable `--demo` build in a temp directory.
- **Delivery to Dom:** `git format-patch` plus a `.bat` applier that makes the
  branch with `git switch --no-track -c <branch> <base>` and applies with
  `git am --keep-cr`. An applier that let the branch track origin/main pushed
  K3, K4 and L1 straight to main on 2026-11-17; never track. Dom publishes and
  merges in GitHub Desktop. Appliers stop on local changes, so never write
  tracked files into his tree directly.
- **Windows mount:** it forbids unlink. Overwrite existing files in place and
  never `rm` there.
- **Shell on Dom's machine:** intermittent. Try it; do not assume either way.
- **GitHub:** Claude's GitHub app currently has read-only access to the repo.
  Pushes are refused (2026-12-15).
- **Housekeeping:** `dist/_incoming/` and the root `b512-*.bat` files on the
  desktop are spent once merged; they are gitignored. `go.mod` says go 1.26, CI
  installs 1.27.x (compatible). 23 desktop working files had CRLF endings
  (2026-11-16); decide on a `.gitattributes` before any Windows-native gofmt.
- Race tests run in the Linux sandbox and in CI, not Windows-native.

## Where the documents live

| Path | What |
| --- | --- |
| `CLAUDE.md` | Operating rules. Read it first. |
| `docs/HANDOFF.md` | This file. Current state, overwritten in place. |
| `docs/notes/YYYY-MM.md` | Append-only history, by month. |
| `docs/notes/handoff-archive_2026-11-18.md` | The old handoff, verbatim. |
| `docs/decisions/` | One file per durable decision (0001 to 0004). |
| `docs/reference/` | Architecture, protocol and PID research. |
| `docs/evidence/captures/` | Raw RDM captures from real rigs. |
| `docs/design/` | Design packages and mockups. |
| `docs/plans/` | Plans and briefs (console-lite, next-work, GDTF library). |

The licensed ANSI/ESTA texts (E1.20, E1.31, E1.37-2, Art-Net 4) live beside the
repo on Dom's machine, never in it. Cite section numbers from them, not memory.
