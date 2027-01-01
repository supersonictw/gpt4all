# Asset provenance status

**Status date:** 2027-01-01
**Scope:** provenance and evidence durability only. This document does not change application behavior or assert that packaging was tested.

## Current result

The read-only scan was run from the repository root with:

```bash
'/home/supersonic/.agents/skills/impeccable/scripts/impeccable' embed-prompt --scan 'build'
```

Result:

```text
SCAN: 15 rasters, 14 missing
```

Here, **missing** means that `embed-prompt` could not recover an embedded origin for the raster. It does not necessarily mean that the file is absent from disk. The scan found 15 PNG rasters under `build/`; `build/appicon.png` is the one with a recovered origin, while the following 14 lack recoverable embedded provenance:

```text
build/android/app/src/main/res/mipmap-hdpi/ic_launcher.png
build/android/app/src/main/res/mipmap-hdpi/ic_launcher_round.png
build/android/app/src/main/res/mipmap-mdpi/ic_launcher.png
build/android/app/src/main/res/mipmap-mdpi/ic_launcher_round.png
build/android/app/src/main/res/mipmap-xhdpi/ic_launcher.png
build/android/app/src/main/res/mipmap-xhdpi/ic_launcher_round.png
build/android/app/src/main/res/mipmap-xxhdpi/ic_launcher.png
build/android/app/src/main/res/mipmap-xxhdpi/ic_launcher_round.png
build/android/app/src/main/res/mipmap-xxxhdpi/ic_launcher.png
build/android/app/src/main/res/mipmap-xxxhdpi/ic_launcher_round.png
build/darwin/dmg-background.png
build/darwin/dmg-file-icon.png
build/ios/icon.png
build/linux/appimage/gpt4all-chat.png
```

Therefore the surface brief's required FINISH sentence is **not currently satisfied**. The sentence is retained verbatim in `.impeccable/surfaces/frontend-src-app-vue.md`, followed by a separate FINISH STATUS rather than being presented as accomplished fact.

## What the sidecar does establish

`.impeccable/asset-provenance.json` has a deliberately narrow scope: assets created or replaced for the Quiet Herbarium redesign and the final review captures. It explicitly makes no clean-provenance claim for pre-existing or unrelated files elsewhere in `build/` or the repository.

The recorded assets include the authored SVG brand mark, its favicon copy, the Chrome-rendered app icon and favicon rasters, icon containers, self-hosted Noto Serif fonts, and the bundled OFL license. The sidecar also records the scoped review captures and their synthetic-fixture exception.

A fresh SHA-256 check during this documentation pass matched **12 of 12 recorded hashes** (11 entries under `assets` plus the recorded working source). This verifies that the recorded bytes still match the sidecar; it does not expand the sidecar's scope to every shipping raster.

The sidecar's narrower scans remain useful but must not be quoted as a whole-build result:

- `.impeccable/review`: historical scoped result `SCAN: 11 rasters, 0 missing`.
- `frontend/public`: historical scoped result `SCAN: 2 rasters, 0 missing`.
- `build/appicon.png`: embedded origin recovered individually.

`rag-source-fixture.png` is visibly and metadata labeled as a synthetic layout fixture. It is not real inference, real RAG-source evidence, or E2E proof.

## Packaging references that need separate review

`build/darwin/Taskfile.yml` defaults include:

- `build/darwin/dmg-background.png` (`DMG_BACKGROUND`, line 154),
- `build/darwin/icons.icns` (`DMG_VOLUME_ICON`, line 155), and
- `build/darwin/dmg-file-icon.icns` (`DMG_FILE_ICON`, line 156).

The raster scan reports missing embedded provenance for `dmg-background.png` and `dmg-file-icon.png`. ICNS files are icon containers rather than PNG rasters supported by this scan, so `dmg-file-icon.icns` also needs an explicit sidecar/provenance review rather than being assumed covered by the PNG result. The existing `build/darwin/icons.icns` has a scoped sidecar hash, but that does not establish provenance for the separate `dmg-file-icon.icns` packaging input.

Android, iOS, and AppImage assets likewise need individual inventory and origin records before any “every shipping raster” claim. A file being present in the working tree is not proof of its origin, license, or packaging readiness.

## Evidence durability

`.impeccable/review/.gitignore` contains `*` and states that the directory is local runtime state, never committed. Consequently, the old review captures and `verification.json` are local-session evidence unless explicitly exported. Durable current material is kept in:

- `docs/verification-current.md` — dated current addendum and storage/test evidence;
- `docs/evidence/computed-styles-2027-01-01.json` — browser computed-style measurements;
- this file — current build-scan scope and known packaging gaps;
- `.impeccable/asset-provenance.json` — the explicitly scoped asset records and hashes.

Do not cite the ignored review directory as durable committed proof without exporting the relevant evidence and its provenance.

## Required follow-up before claiming completion

1. Inventory every raster and icon container referenced by packaging configuration, not only files created during the redesign.
2. For each asset, record its source/authoring command, license where applicable, SHA-256, and either recoverable embedded origin or an explicit sidecar provenance record.
3. Re-run the build scan and packaging-reference review. Do not claim the FINISH requirement is met while the scan remains `14 missing` or while packaging inputs are unreviewed.
4. Export any evidence that must survive the session under `docs/` or another durable, intentionally tracked location.
5. Keep real GGUF/RAG E2E and the unimplemented coarse-pointer behavior as separate known gaps; asset provenance work does not close them.
