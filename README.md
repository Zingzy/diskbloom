# ✿ diskbloom

A fast, pastel **disk-space visualizer for your terminal** — a WizTree-style
treemap that renders right in your shell. Point it at a directory and it draws a
colored block map of what's eating your space, sized by file, colored by type,
navigable by keyboard or mouse.

```
✿ diskbloom                                                  40.8 MB · 12 files
~/demo
╭───────────────────────────────┬──────────────────────────────────╮
│                               │                                  │
│                               │           node_modules/          │
│                               │           15.9 MB · 38%          │
│            Videos/            │                                  │
│         18.0 MB · 44%         ├──────────────────────┬───────────┤
│                               │     dataset.zip      │ photo.png │
│                               │     5.1 MB · 12%     │ 1.8MB · 4%│
╰───────────────────────────────┴──────────────────────┴───────────╯
←↑↓→ move · enter open · esc up · ? help · q quit        Videos/  18.0 MB
```

## Install & run

```bash
go build -o diskbloom .
./diskbloom            # scan the current directory
./diskbloom ~/Movies   # scan a specific path
```

Requires Go 1.24+. A truecolor terminal is recommended for the full palette.

## Controls

| Key | Action |
| --- | --- |
| `←↑↓→` / `hjkl` | move between regions (spatial — picks the neighbor with the most shared edge) |
| `enter` | open — drill into a folder, or launch a file in its default app |
| `space` | Quick Look preview the selected item (macOS) |
| `ctrl+x` | delete dialog — type `delete`, then `enter` = Trash · `shift+enter` = permanent |
| `esc` / `backspace` | go up a level |
| `tab` | move focus between the treemap and the tree pane |
| `→` / `←` | (tree focus) expand / collapse a folder |
| `t` | toggle the WizTree-style tree pane |
| `m` | toggle the extension color map (legend) |
| `f` | toggle fill style (outline / solid) |
| `r` | rescan |
| `?` | toggle expanded help |
| `q` / `ctrl+c` | quit |
| mouse | click a region to select; click again to open |

## How it works

Three independent concerns, three packages:

- **`internal/scan`** — the speed core. A concurrent `os.ReadDir` walker with
  bounded parallelism (`2×GOMAXPROCS`), using directory-entry types to avoid
  stat-ing folders, reading each file's **on-disk allocation** (`blocks × 512`,
  what WizTree calls "Allocated"), and de-duplicating hard links by `{dev, ino}`
  so shared data is counted once. This lands in the same performance tier as
  [`gdu`](https://github.com/dundee/gdu)/[`diskus`](https://github.com/sharkdp/diskus)
  — roughly an order of magnitude faster than `du`. The `Scanner` interface
  leaves room for a macOS `getattrlistbulk` fast path (see Roadmap).

- **`internal/treemap`** — pure geometry: the
  [squarified treemap algorithm](https://www.win.tue.nl/~vanwijk/stm.pdf)
  (Bruls, Huizing & van Wijk). Includes **cell-aspect correction** so blocks
  look square on screen instead of as tall slivers (terminal cells are ~2× taller
  than wide). Fully unit-tested.

- **`internal/render`** — turns rectangles into styled cells. The treemap is
  **recursive** (WizTree-style): each region is subdivided to show its contents,
  so a folder that dominates a level reads as a mosaic of its files rather than
  one empty block. **Fused rounded borders** (adjacent regions share a boundary
  line via a bitmask box-merge → `┼ ┤ ┬` junctions, not doubled lines), top-
  anchored region titles, and a WizTree-style **extension color map**.

- **`internal/theme`** — the palette plus per-extension colors: file types are
  ranked by total size and assigned hues stepped by the golden angle, so the
  types you actually have are the most distinct. Folders take the color of their
  dominant content; brightness scales with size for contrast.

The `internal/ui` package is the [Bubble Tea v2](https://charm.land) app
(`charm.land/{bubbletea,bubbles,lipgloss}/v2`) gluing them together.

## Prior art / credit

- **[WizTree](https://diskanalyzer.com/)** — the Windows tool this emulates.
- **[diskonaut](https://github.com/imsnif/diskonaut)** — the closest prior art
  for a terminal treemap; its spatial navigation and border-merge ideas inspired
  this.
- **[gdu](https://github.com/dundee/gdu)** — the reference fast Go scanner.

## Done

- [x] WizTree-style nested (recursive) treemap
- [x] per-extension color map / legend, rank-assigned for distinctness
- [x] folders colored by dominant content
- [x] dual-pane tree view with size bars
- [x] Quick Look preview (`space`) + open in default app (`enter`)
- [x] delete to Trash / permanent, with tiered type-to-confirm
- [x] expandable tree pane with focus toggle (`tab`) + per-folder expand/collapse

## Roadmap

- [ ] macOS `getattrlistbulk` fast path (the last ~5× — batches name+size+type
      per syscall, like [`dumac`](https://github.com/healeycodes/dumac))
- [ ] live-updating treemap that grows while scanning
- [ ] aggregated "small files" tile + zoom, instead of hiding tiny entries
- [ ] half-block (`▀`) rendering mode for double-resolution density
