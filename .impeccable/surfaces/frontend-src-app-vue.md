---
version: 1
slug: "frontend-src-app-vue"
primary_target: "frontend/src/App.vue"
related_targets: ["frontend/src/index.css","frontend/src/components/AppSidebar.vue","frontend/src/components/PageShell.vue","frontend/src/components/ModelsView.vue","frontend/src/components/DocsView.vue","frontend/src/components/ServerView.vue","frontend/src/components/SettingsView.vue"]
---

# GPT4All Chat desktop surface

## Scope

Whole Wails desktop frontend: chat first, with independent Models, Docs, Server, and Settings views. Mode: Operate. Audience: everyday local AI assistant users, with advanced workflows preserved. Job: chat and obtain document-grounded answers without exposing machinery.

**Required proof:** real model/state labels, real conversations, and real RAG sources; no invented claims. Real GGUF inference and real RAG-source rendering have not been exercised, so those proofs remain open.

**Evidence on hand:** source inspection, native UI/empty-state/persistence checks, historical scoped review verdicts, and browser computed-style measurements in `docs/evidence/computed-styles-2027-01-01.json`. The browser measurements do not include Wails backend services. `rag-source-fixture.png` and the chip fixture are synthetic layout evidence only, not inference or RAG E2E evidence. The current verification addendum is `docs/verification-current.md`; older values in `.impeccable/review/verification.json` are timestamped history.

Constraints: preserve all Go services, data, five capabilities, en/zh-TW, light/dark/system, keyboard access, responsive behavior, and the user-pinned visible locale label 正體中文. User-pinned corrections: no top chat navigation/title/workspace bar; navigation, theme, and language live in the collapsible sidebar, and advanced pages use content headings. Focus-chat mode collapses the desktop sidebar to zero width and dismisses the mobile drawer, leaving one round hamburger button at the content area’s upper left to reopen it; this button must not introduce a top bar.

The current reopen button is 36px at widths ≥768px and 40px below 768px. The additional user-pinned 40px coarse-pointer override is **not implemented**: a 1440px touch context reported `pointer: coarse = true` and a 36px button on 2027-01-01. Do not describe the coarse-pointer requirement as verified or complete.

The earlier four-fix verdict was `ship` only for RAG presentation, global Escape, mobile focus containment, and persistence verification. The follow-up `ship` verdict covered only the 正體中文 copy edit and its regressions. Neither verdict is whole-surface approval, real-inference approval, or real-RAG approval.

## Direction contract

**THESIS:** A calm local assistant that makes document evidence feel gathered rather than computed; it refuses the dense developer-console chat and the generic editorial poster.

**OWN-WORLD:** Plate Cream `#F6F1E6`, Porcelain `#FFFDF8`, Leaf Green `#2E5E3D`, Sage `#7FA37A`, Graphite `#5F685E` in the build (the direction sketch’s `#4A4A4A` is superseded by the build), Fruit Black `#1A1D1A`; dark Winter Husk `#121714`, Surface `#1B241D`, Elevated `#243027`, Border `#334137`, Silver Sage `#C4D0C2`, Leaf Light `#8FBF8A`. Dark `secondary-foreground` and `accent-foreground` are Silver Sage, not Leaf Light. Inter/system Latin with Noto Sans CJK TC for UI, Noto Serif CJK TC only for welcome and source titles, and the documented Server endpoint mono exception. Quiet density, standard controls, unboxed assistant prose, and source captions whose titles and scores share a baseline while icons are center-aligned. Buttons show a pointer cursor; disabled buttons show not-allowed. The reader works at a desk in changing daylight: Plate Cream for daytime reading and Winter Husk for evening, with System following the OS.

**STORY:** The visitor opens a familiar history sidebar, starts or resumes a conversation without a top workspace bar, collapses the sidebar for a focused chat and reopens it from one round hamburger button, checks model state in the composer’s details, and understands document evidence from a quiet source strip. Advanced pages remain reachable without competing with chat.

**FIRST VIEWPORT:** A collapsible 248px sidebar owns brand, chat/history, advanced navigation, theme, and language. On desktop it expands beside the content or collapses to zero width; on mobile it is an offcanvas drawer. When closed, one circular hamburger button—currently 36px at widths ≥768px and 40px below 768px—floats at the upper left without creating a header. The coarse-pointer override remains a known gap. Chat has no top title or navigation bar; its centered max-860px reading column and composer use the available main area. Models/Docs/Server/Settings remain independent ghost controls, and their content headings clear the floating button. The only signature is the source caption strip, present only when sources exist, with baseline-aligned titles/scores and center-aligned icons.

**FORM:** Challenger 2 of 6, Quiet Herbarium—a botanical folio fused with a standard chat shell; seed:4b6244e81d516899. User-pinned structural corrections: the reference’s top workspace header is intentionally not carried into this build; its collapsible sidebar and circular nav-pill behavior are carried into a headerless focus-chat mode.

**FINISH:** "unreviewed and undocumented is unfinished; this build ends with the finish review, the verdict, DESIGN.md, and every shipping raster carrying its provenance"

**FINISH STATUS:** Not fully satisfied. The finish review and `DESIGN.md` exist, but the read-only build scan returned `SCAN: 15 rasters, 14 missing`; the scoped created/replaced-asset sidecar does not establish provenance for every shipping raster. See `docs/asset-provenance-status.md` and `.impeccable/asset-provenance.json`. Real GGUF/RAG E2E and the coarse-pointer override also remain open. `.impeccable/review/.gitignore` marks that directory as local runtime state, so durable current evidence is exported under `docs/` rather than treated as committed review proof.
