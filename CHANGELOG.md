# Changelog

## 1.0.2 - 2026-12-03

- Settings folder, startup entry and internal names no longer carry the Lumio prefix. Existing settings and the startup entry are copied once on first start (never overwritten, old copy left in place).

## 1.0.1 - 2026-12-01

Colors only, no behavior change.

- Boo the ghost is now warm off-white with a brown eye (it was pale periwinkle with a navy eye).
- Demo card, floor, shadow and cursor outline use warm cream and brown instead of lavender and violet tints.
- The CI window snapshot backdrop is warm charcoal instead of navy.
- Highlight, ground shadow, cheeks, mouth and eye glints are flat opaque solid colors (the shadow shrinks when the blob lifts instead of fading). No alpha-blended shapes remain in the skins.
- The demo GIF now uses a palette built from each frame. The old fixed web palette turned the background gray and added teal and magenta dither specks.
- README images redrawn from the new colors. The old "real window" picture was taken on a navy backdrop and is removed until CI records a new one.

## 1.0.0 - 2026-11-30

First release.

- Five squishies: Lime (slime), Mochi (cat), Boo (ghost), Sunny (star), Bean (pink bean).
- Gravity, bouncing off the floor and the side walls, squash and stretch on every impact.
- Drag to grab, throw to fling; click to boop (jump plus hearts).
- Tray menu: squishy, size, pause, put it back in the corner, start with Windows, quit.
- Remembers squishy, size and position between runs.
- Pure Go, no cgo, no third-party runtime, no network.
