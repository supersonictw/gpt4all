---
name: GPT4All Chat
description: "Quiet Herbarium design system for the GPT4All Chat Wails desktop app: headerless focus chat, a collapsible 248px sidebar, and shared-baseline document source captions."
colors:
  background: "hsl(41.2 47.1% 93.3%)"
  foreground: "hsl(120 5.5% 10.8%)"
  card: "hsl(42.9 100% 98.6%)"
  primary: "hsl(138.8 34.3% 27.5%)"
  primary-foreground: "hsl(42.9 100% 98.6%)"
  secondary: "hsl(90 25.9% 89.4%)"
  secondary-foreground: "hsl(138.8 34.3% 27.5%)"
  muted-foreground: "hsl(114 5.1% 38.8%)"
  accent: "hsl(96 26.3% 88.8%)"
  accent-foreground: "hsl(138.8 34.3% 27.5%)"
  destructive: "hsl(2.3 76.2% 39.6%)"
  warning: "hsl(26 90.5% 37.1%)"
  border: "hsl(42 20.8% 81.2%)"
  input: "hsl(41.7 9.2% 51.2%)"
  ring: "hsl(138.8 34.3% 27.5%)"
  sidebar: "hsl(42.4 36.2% 90.8%)"
  sidebar-foreground: "hsl(120 5.5% 10.8%)"
  source: "hsl(112.7 18.2% 55.9%)"
typography:
  display:
    fontFamily: '"Noto Serif", "Noto Serif CJK TC", "Noto Serif TC", serif'
    fontSize: "1.875rem"
    fontWeight: 600
    lineHeight: "2.25rem"
    letterSpacing: "-0.02em"
  headline:
    fontFamily: 'Inter, "Noto Sans", "Noto Sans CJK TC", "Noto Sans TC", "PingFang TC", "Microsoft JhengHei", sans-serif'
    fontSize: "1.25rem"
    fontWeight: 600
    lineHeight: "1.75rem"
    letterSpacing: "-0.02em"
  title:
    fontFamily: 'Inter, "Noto Sans", "Noto Sans CJK TC", "Noto Sans TC", "PingFang TC", "Microsoft JhengHei", sans-serif'
    fontSize: "0.875rem"
    fontWeight: 600
    lineHeight: "1.25rem"
  root:
    fontFamily: 'Inter, "Noto Sans", "Noto Sans CJK TC", "Noto Sans TC", "PingFang TC", "Microsoft JhengHei", sans-serif'
    fontSize: "0.875rem"
    fontWeight: 400
    lineHeight: 1.5
  body:
    fontFamily: 'Inter, "Noto Sans", "Noto Sans CJK TC", "Noto Sans TC", "PingFang TC", "Microsoft JhengHei", sans-serif'
    fontSize: "0.875rem"
    fontWeight: 400
    lineHeight: "1.25rem"
  message:
    fontFamily: 'Inter, "Noto Sans", "Noto Sans CJK TC", "Noto Sans TC", "PingFang TC", "Microsoft JhengHei", sans-serif'
    fontSize: "0.875rem"
    fontWeight: 400
    lineHeight: "1.5rem"
  prose:
    fontFamily: 'Inter, "Noto Sans", "Noto Sans CJK TC", "Noto Sans TC", "PingFang TC", "Microsoft JhengHei", sans-serif'
    fontSize: "0.95rem"
    fontWeight: 400
    lineHeight: 1.75
  label:
    fontFamily: 'Inter, "Noto Sans", "Noto Sans CJK TC", "Noto Sans TC", "PingFang TC", "Microsoft JhengHei", sans-serif'
    fontSize: "0.75rem"
    fontWeight: 400
    lineHeight: "1rem"
  label-strong:
    fontFamily: 'Inter, "Noto Sans", "Noto Sans CJK TC", "Noto Sans TC", "PingFang TC", "Microsoft JhengHei", sans-serif'
    fontSize: "0.75rem"
    fontWeight: 500
    lineHeight: "1rem"
  hint:
    fontFamily: 'Inter, "Noto Sans", "Noto Sans CJK TC", "Noto Sans TC", "PingFang TC", "Microsoft JhengHei", sans-serif'
    fontSize: "0.6875rem"
    fontWeight: 400
    lineHeight: "1rem"
  button:
    fontFamily: 'Inter, "Noto Sans", "Noto Sans CJK TC", "Noto Sans TC", "PingFang TC", "Microsoft JhengHei", sans-serif'
    fontSize: "0.875rem"
    fontWeight: 500
    lineHeight: "1.25rem"
  button-compact:
    fontFamily: 'Inter, "Noto Sans", "Noto Sans CJK TC", "Noto Sans TC", "PingFang TC", "Microsoft JhengHei", sans-serif'
    fontSize: "0.75rem"
    fontWeight: 500
    lineHeight: "1rem"
  select:
    fontFamily: 'Inter, "Noto Sans", "Noto Sans CJK TC", "Noto Sans TC", "PingFang TC", "Microsoft JhengHei", sans-serif'
    fontSize: "0.75rem"
    fontWeight: 400
    lineHeight: "normal"
  mono:
    fontFamily: '"JetBrains Mono", "Noto Sans Mono CJK TC", ui-monospace, SFMono-Regular, Menlo, monospace'
    fontSize: "0.75rem"
    fontWeight: 400
    lineHeight: "1.5rem"
  source-title:
    fontFamily: '"Noto Serif", "Noto Serif CJK TC", "Noto Serif TC", serif'
    fontSize: "0.875rem"
    fontWeight: 500
    lineHeight: "1.25rem"
rounded:
  sm: "8px"
  md: "10px"
  lg: "12px"
  xl: "16px"
  full: "999px"
spacing:
  "2": "0.5rem"
  "3": "0.75rem"
  "4": "1rem"
  "6": "1.5rem"
components:
  button-primary-single-line:
    backgroundColor: "{colors.primary}"
    textColor: "{colors.primary-foreground}"
    typography: "{typography.button}"
    rounded: "{rounded.lg}"
    padding: "8px 12px"
    height: "36px"
  button-primary-compact:
    backgroundColor: "{colors.primary}"
    textColor: "{colors.primary-foreground}"
    typography: "{typography.button-compact}"
    rounded: "{rounded.lg}"
    padding: "0 12px"
    height: "36px"
  button-primary-tall:
    backgroundColor: "{colors.primary}"
    textColor: "{colors.primary-foreground}"
    typography: "{typography.button}"
    rounded: "{rounded.lg}"
    padding: "0 12px"
    height: "40px"
  button-ghost-single-line:
    backgroundColor: "{colors.card}"
    textColor: "{colors.foreground}"
    typography: "{typography.button}"
    rounded: "{rounded.lg}"
    padding: "8px 12px"
    height: "38px"
  button-ghost-compact:
    backgroundColor: "{colors.card}"
    textColor: "{colors.foreground}"
    typography: "{typography.button-compact}"
    rounded: "{rounded.lg}"
    padding: "0 12px"
    height: "36px"
  icon-button-reopen:
    backgroundColor: "{colors.card}"
    textColor: "{colors.muted-foreground}"
    rounded: "{rounded.full}"
    height: "36px"
    width: "36px"
  icon-button-reopen-small-viewport:
    backgroundColor: "{colors.card}"
    textColor: "{colors.muted-foreground}"
    rounded: "{rounded.full}"
    height: "40px"
    width: "40px"
  icon-button-close:
    backgroundColor: "transparent"
    textColor: "{colors.muted-foreground}"
    rounded: "{rounded.full}"
    height: "36px"
    width: "36px"
  input-field:
    backgroundColor: "{colors.card}"
    textColor: "{colors.foreground}"
    typography: "{typography.body}"
    rounded: "{rounded.lg}"
    padding: "0 12px"
    height: "40px"
  input-field-compact:
    backgroundColor: "{colors.card}"
    textColor: "{colors.foreground}"
    typography: "{typography.label}"
    rounded: "{rounded.lg}"
    padding: "0 12px"
    height: "36px"
  input-field-search:
    backgroundColor: "{colors.card}"
    textColor: "{colors.foreground}"
    typography: "{typography.label}"
    rounded: "{rounded.lg}"
    padding: "0 12px 0 36px"
    height: "36px"
  select-field:
    backgroundColor: "{colors.card}"
    textColor: "{colors.foreground}"
    typography: "{typography.select}"
    rounded: "{rounded.lg}"
    padding: "0 12px"
    height: "40px"
  select-field-compact:
    backgroundColor: "{colors.card}"
    textColor: "{colors.foreground}"
    typography: "{typography.select}"
    rounded: "{rounded.lg}"
    padding: "0 8px"
    height: "36px"
  sidebar-nav-item:
    backgroundColor: "transparent"
    textColor: "{colors.muted-foreground}"
    typography: "{typography.label-strong}"
    rounded: "{rounded.lg}"
    padding: "8px 12px"
  card:
    backgroundColor: "{colors.card}"
    rounded: "{rounded.xl}"
    padding: "16px"
  chip:
    backgroundColor: "{colors.secondary}"
    textColor: "{colors.secondary-foreground}"
    typography: "{typography.label}"
    rounded: "{rounded.full}"
    padding: "2px 8px"
  composer:
    backgroundColor: "{colors.card}"
    rounded: "26px"
    padding: "8px"
  user-bubble:
    backgroundColor: "{colors.primary}"
    textColor: "{colors.primary-foreground}"
    typography: "{typography.message}"
    rounded: "{rounded.lg}"
    padding: "12px 16px"
  source-strip:
    backgroundColor: "transparent"
    rounded: "0px"
    padding: "12px 0"
---

# Design System: GPT4All Chat

## Overview

**Creative North Star: "Quiet Herbarium"**

GPT4All Chat is a calm local assistant dressed as a botanical folio fused with a standard chat shell (direction: Quiet Herbarium, challenger 2 of 6, seed 4b6244e81d516899). Document evidence should feel gathered rather than computed: answers arrive as unboxed prose on warm paper, and the only ornament is a leaf mark plus a quiet strip of source captions. The design refuses both the dense developer-console chat and the generic editorial poster.

The interface is headerless by conviction. No top title, navigation, workspace, or model-status bar sits over the chat. A collapsible 248px sidebar owns brand, history, advanced navigation, theme, and language. Model state lives in the composer’s details disclosure, while Models, Docs, Server, and Settings remain independent ghost controls whose content headings clear the floating reopen button.

The reader works at a desk in changing daylight. Light theme is Plate Cream paper for daytime reading, dark theme is Winter Husk for evening, and System follows the OS. The interface ships in English and Traditional Chinese with the visible locale label read exactly as 正體中文. Every enabled button shows a pointer cursor and every disabled button shows not-allowed.

**Key Characteristics:**
- Headerless focus chat with a centered max-860px reading column and a bottom composer.
- A 248px sidebar that expands beside content on desktop, collapses to zero width, and becomes a focus-trapped offcanvas drawer below 768px.
- One circular reopen button, currently 36px at widths ≥768px and 40px below 768px, floating at left-3 top-3 without creating a header.
- Unboxed assistant prose (.msg-prose, 0.95rem/1.75, max 75ch) beside 32px leaf avatars; user messages alone get a leaf-green bubble.
- A source caption strip in which document titles and relevance scores share a baseline while leaf icons are center-aligned.
- Light/dark/system themes and en/zh-TW locales, with the visible Traditional Chinese label 正體中文.
- Pointer cursors on enabled buttons, not-allowed on disabled buttons, and a global 2px focus-visible outline in the ring color.

**Known gaps:**
- The user-pinned additional 40px coarse-pointer override is not implemented. A 1440px touch context reported `pointer: coarse = true` and a 36px reopen button on 2027-01-01; see `docs/evidence/computed-styles-2027-01-01.json`.
- Real GGUF inference and real RAG-source rendering have not been exercised. The source-strip layout evidence is synthetic and is not end-to-end evidence.
- Shipping-raster provenance is incomplete. The scoped inventory and the remaining gap are recorded in `.impeccable/asset-provenance.json` and `docs/asset-provenance-status.md`.

## Colors

A warm paper palette with a single leaf-green accent: cream and porcelain surfaces, fruit-black ink, sage reserved for evidence, and a husk-toned dark theme for evening reading. Frontmatter records the light (`:root`) canonical values; the dark (`.dark`) equivalents are listed here and in the sidecar.

### Primary

- **Leaf Green** (#2E5E3D; `primary` and `ring` in light): primary buttons, the send button, active nav borders, focus rings, and status dots. In dark theme, `primary`, `ring`, and `source` become **Leaf Light** (#8FBF8A).
- **Foreground roles are token-specific.** In light theme, `secondary-foreground` and `accent-foreground` are Leaf Green; in dark theme they are **Silver Sage** (#C4D0C2), not Leaf Light. `primary-foreground` is Porcelain in light and Winter Husk in dark.
- **Sage** (#7FA37A; `source` in light): reserved for source-strip leaf icons and evidence tint, never for decoration. Dark theme uses Leaf Light for `source`.

### Neutral

- **Plate Cream** (#F6F1E6; `background` light): the daytime reading surface; dark equivalent **Winter Husk** (#121714).
- **Porcelain** (#FFFDF8; `card` and `primary-foreground` light): cards, inputs, composer, and text on leaf green; dark equivalents are **Surface** (#1B241D) for cards and Winter Husk for primary-foreground.
- **Fruit Black** (#1A1D1A; `foreground` and `sidebar-foreground` light): primary text ink; dark equivalent **Silver Sage** (#C4D0C2).
- **Graphite** (#5F685E; `muted-foreground` light): secondary labels and meta text. The build’s value sits slightly lighter and greener than the direction sketch’s Graphite #4A4A4A; the build wins. Dark equivalent is muted silver sage (#9AA99A).
- **Sidebar Cream** (#F0EBDF; `sidebar` light): the sidebar wash, one tonal step below the background; dark equivalent is deeper husk (#101511).
- **Parchment / Warm Gray** (#D9D3C5 `border`, #8E8777 `input` light): hairline borders, input outlines, and the scrollbar thumb; dark equivalents are **Border** (#334137) and husk gray (#66786A).
- **Pale Leaf / Accent Sage** (#E4EBDD `secondary`, #E1EADB `accent` light): chips, hover washes, selected rows, and text selection; dark equivalent is **Elevated** (#243027) for both.
- Feedback hues stay muted until needed: **Brick** destructive (#B21E18 light, #F87171 dark) and **Amber** warning (#B45309 light, #D8A24A dark) appear only in status dots, error text, and delete affordances.

**The One Accent Rule.** Leaf green is the only saturated action accent; sage appears solely in source evidence, and destructive/warning hues appear solely in status and error affordances. Dark-theme foreground roles must be named token by token rather than assumed to share one accent value.

**The Daylight Desk Rule.** Light theme is Plate Cream paper for daytime reading, dark theme is Winter Husk for evening, and System follows the OS. Never invent a third “dim” theme or hand-pick per-screen backgrounds outside the semantic tokens.

## Typography

**Display / Body / Label-Mono Fonts:** Display and source titles use Noto Serif with Noto Serif CJK TC fallback (self-hosted Latin WOFF2, weights 400–600). UI and body text use Inter with Noto Sans, Noto Sans CJK TC, Noto Sans TC, PingFang TC, and Microsoft JhengHei fallbacks. JetBrains Mono with Noto Sans Mono CJK TC fallback is reserved for the Server view’s endpoint block.

### Hierarchy

- **Display** (Noto Serif, 600, 30px/36px, tracking -0.02em): the welcome title only, centered under a 34px leaf icon.
- **Headline** (Inter, 600, 20px/28px, tracking -0.02em): advanced-page content headings in PageShell’s max-w-5xl column; these are content headings, not a top bar.
- **Title** (Inter, 600, 14px/20px): section headings, the sidebar brand, and strong row labels.
- **Root** (Inter, 400, 14px/21px): the computed body default from the root font size and unitless 1.5 line height.
- **Body** (Inter, 400, 14px/20px): the Tailwind `text-sm` role used by settings inputs and many controls.
- **Message** (Inter, 400, 14px/24px): welcome body copy, user messages, and the composer textarea (`leading-6`).
- **Prose** (Inter, 400, 15.2px/1.75, max 75ch): unboxed assistant messages via `.msg-prose`.
- **Label** (Inter, 400, 12px/16px): history counts, relevance scores, chips, and compact input text.
- **Label strong** (Inter, 500, 12px/16px): history headings, compact buttons, and selected metadata that explicitly use `font-medium`.
- **Hint** (Inter, 400, 11px/16px): the composer Enter hint. The locale button is a separate 11px/500 case.
- **Button** (Inter, 500, 14px/20px): standard `text-sm font-medium` actions.
- **Button compact** (Inter, 500, 12px/16px): `text-xs font-medium` actions such as composer Load Model.
- **Select** (Inter, 400, 12px with `line-height: normal`): compact select controls; settings selects use 14px with the same `normal` computed line height.
- **Mono** (JetBrains Mono, 400, 12px/24px): the Server endpoint block only.
- **Source title** (Noto Serif, 500, 14px/20px): document names in the source strip.

**The Serif Reserve Rule.** Noto Serif appears only in the welcome title and source document titles. Other UI text uses the Inter/Noto Sans stack, except the explicitly documented Server endpoint mono block.

## Layout

The shell is a full-height flex row: a 248px sidebar beside a fluid main area, with quiet density throughout.

- **Sidebar.** 248px wide with a 54px brand row. At widths ≥768px it sits static beside content and collapses to zero width with a 200ms ease-out transform/width transition. Below 768px it is a fixed offcanvas drawer over a 40% black scrim, focus-trapped, and closed by Escape or scrim click. Escape on desktop collapses the sidebar and returns focus to the reopen button.
- **Reopen button.** Exactly one circular hamburger button floats at fixed left-3 top-3 (12px) with z-30. Current implementation is 36px at widths ≥768px and 40px below 768px, with a card background and input-colored border. It creates no header. The additional coarse-pointer requirement remains a known gap rather than a verified feature.
- **Chat column.** Centered max-w-[860px] with px-4 md:px-8, 64px top padding, and pb-6 md:pb-8; messages stack at 24px.
- **Advanced pages.** PageShell centers a max-w-5xl (1024px) column with the same padding rhythm; a content header (headline, description, optional actions) replaces any top bar.
- **Composer.** A bottom footer with a 1px top border and safe-bottom padding `max(0.75rem, env(safe-area-inset-bottom))`. Inside the 860px column are the model/details disclosure and the 26px-rounded composer, whose textarea auto-grows between 40px and 160px.
- **Rhythm and breakpoints.** Spacing uses Tailwind v4’s 4px-base numeric scale, observed at steps 2 (8px), 3 (12px), 4 (16px), and 6 (24px). Breakpoints are sm 640px, md 768px (sidebar behavior and chat padding), and lg 1024px (Docs splits into a 240px collections column plus a fluid main).

**The No Top Bar Rule.** Chat never carries a top title, navigation, workspace, or model-status bar. Identity, history, theme, and language live in the sidebar; model state lives in the composer’s details; advanced pages use content headings that clear the floating button. Introducing any top bar is a regression, not a variant.

## Elevation & Depth

The system is flat with tonal layering: no resting component carries an ambient, structural, or hover box-shadow. Documented focus rings are the only exception. Depth comes from stepped surfaces—background, sidebar, card, accent—separated by 1px hairlines, like ink rules on paper. The mobile drawer alone dims the content beneath a 40% black scrim.

**Shadow Vocabulary:**
- `focus-ring`: 0 0 0 2px primary at 20% opacity on inputs, selects, and the composer’s focus-within state.
- `focus-outline`: 2px solid var(--ring) with 2px offset, applied globally through `:focus-visible`.
- No ambient, structural, or hover shadows exist; do not add them.

**The Flat Folio Rule.** Surfaces never float on shadows; layering is tonal (cream → porcelain → sage tint) plus hairline borders, so the UI reads as a folio page rather than stacked cards.

## Shapes

Corner radius derives from a single base, `--radius: 0.75rem` (12px): sm 8px, md 10px, lg 12px, xl 16px, and canonical full 999px for circular controls.

- Controls—buttons, inputs, selects, the details disclosure, and nav rows—use rounded-lg (12px); the theme segmented control’s buttons use rounded-md (10px).
- Cards and panels use rounded-xl (16px).
- Circular language is reserved for icon buttons, the 32px leaf avatar, 8px status dots, chips, progress tracks, and the scrollbar thumb.
- Two intentional exceptions are the user bubble (12px with one 4px corner) and the composer (26px). The source strip is unboxed: border-y only, zero radius, transparent background.
- **Canonical versus computed radius:** frontmatter and sidecar snippets use canonical 999px. Tailwind’s built `.rounded-full` declaration is 2147483647px, and browsers clamp that enormous value when computing layout. This is a serialization/computed-style distinction, not a request to replace the canonical token.

**The Paper, Not Pills Rule.** Fully rounded shapes belong only to circular icon controls, avatars, status dots, chips, progress tracks, and the scrollbar thumb. Containers stay at 12–16px, with the two named exceptions, so pages read as paper folios rather than pill soup.

## Components

**Buttons — measured variants.** Single-line heights below are computed from the current content, padding, and border; they are not a request to force every action to one fixed height.

| Variant | Current single-line height | Padding | Type | Examples |
| --- | ---: | --- | --- | --- |
| Primary auto | 36px | 8px 12px | 14px/20px, 500 | Models Use/Download, Settings Save |
| Primary compact | 36px | 0 12px | 12px/16px, 500 | Composer Load Model |
| Primary tall | 40px | 0 12px (16px horizontal for Browse Models) | 14px/20px, 500 | Explicit `h-10` actions, Browse Models |
| Ghost auto | 38px | 8px 12px | 14px/20px, 500 | Load Catalog, Settings theme buttons, bordered model actions |
| Ghost compact | 36px | 0 12px | 12px/16px, 500 | Sidebar New Chat |

Primary actions use bg-primary text-primary-foreground and hover to primary/90. Ghost actions use a 1px border, bg-card, and an accent hover wash. Disabled actions reduce opacity and show not-allowed; enabled actions show pointer. Focus-visible uses the global 2px outline.

**Icon buttons.** The reopen button is 36px at widths ≥768px and 40px below 768px, with a 1px input-colored border and card background. The sidebar close button is 36px with a transparent background, no border, and a left-chevron (`<`) icon. The send button is a 40px primary circle with a 17px icon. These are separate anatomical variants, not one shared bordered-card style. The coarse-pointer override remains unimplemented.

**Inputs and selects.** Settings inputs and selects are 40px high with 12px horizontal padding; text inputs use 14px/20px and selects compute `line-height: normal`. Compact model-path input and sidebar search are 36px high with 12px/16px text. The collection select is 36px with 8px horizontal padding and `line-height: normal`. Sidebar search uses 36px left padding for its icon and 12px right padding. All use rounded-lg, border-input, bg-card, a primary caret where applicable, and a primary border plus 2px primary/20 ring on focus.

**Cards and panels.** The canonical `card` token is rounded-xl (16px), a 1px border, bg-card, and 16px padding; it is a variant, not a universal panel rule. Existing padding varies by purpose: Docs collections use `p-3` (12px), Docs embedding/document-path sections and Server controls use `p-4` (16px), and Settings sections use `p-4 sm:p-5` (16px/20px). List panels commonly use `px-4 py-3` headers/rows with `divide-y` or border-b/border-t hairlines. Empty states are plain muted text inside the relevant panel.

**Chips.** rounded-full bg-secondary, 2px 8px padding, 12px/16px text at weight 400, tabular-nums, and secondary-foreground. The Server view’s “Local only” badge adds a border with 4px 10px padding.

**Sidebar navigation.** History rows use rounded-lg, 8px padding, and 14px text; active rows use border-primary/30 bg-accent text-accent-foreground, while idle rows use muted-foreground with an accent hover wash. Advanced items are separate borderless 12px/500 ghost rows: idle rows use muted-foreground with bg-accent/50 hover, and active rows use bg-accent/70 text-accent-foreground without the history row’s primary border. The theme control is a three-column segmented group (rounded-lg border bg-card, 4px padding) of 32px rounded-md icon buttons with aria-pressed. The locale button shows EN or 正體中文 at 11px/500.

**Composer and model details.** A details disclosure (rounded-lg border bg-card text-xs) summarizes model state with an 8px status dot and expands to model path, collection select, and a tools checkbox. The composer is rounded-[26px] with border-input bg-card and 8px padding. Its transparent textarea is 14px/24px, 8px 12px padding, min 40px and max 160px; the circular send button is 40px. Focus-within sets a primary border and 2px primary/20 ring. A centered 11px/16px muted hint sits underneath.

**Message bubbles.** User messages alone are boxed: right-aligned, max-w-[85%] (82% at md+), 12px radius with one 4px corner, bg-primary text-primary-foreground, 12px 16px padding, and 14px/24px text. Assistant messages are unboxed: a 32px rounded-full bg-accent leaf avatar, a 12px muted name line, then `.msg-prose` at 0.95rem/1.75 and max 75ch. Streaming appends a 2px cursor blinking at 1s steps(2, start).

**Source strip (signature).** Rendered only when sources exist: a border-y border-border band with 12px vertical padding, zero radius, and a transparent background. The flex-wrap list and items use baseline alignment for document titles and relevance scores; the 12px leaf icon is deliberately `self-center`, not baseline-aligned. Titles use Noto Serif 14px/20px at weight 500, scores use 12px/16px at weight 400 with tabular-nums, column gap is 20px, and row gap is 8px. Entering strips reveal over 180ms cubic-bezier(0.16, 1, 0.3, 1) with a 4px rise and clip-path wipe; the heading is sr-only. Layout is verified against a synthetic fixture only—real GGUF inference and real RAG-source rendering remain unexercised.

**The Shared Baseline Rule.** Source document titles and relevance scores share a baseline inside an unboxed border-y strip; leaf icons are center-aligned. If evidence needs a card, a background fill, or mixed text alignment, it is no longer the signature strip.

**Feedback.** Error presentation is variant-specific rather than universal. Chat errors use a flex row with rounded-lg bg-secondary, 8px 12px padding, 14px text-destructive, and a 16px alert icon (`role="alert"`). Models errors use a rounded-lg bordered bg-card row with 8px 12px padding and no icon. Docs, Server, and Settings errors are plain 14px text-destructive rows with `role="alert"` (Server and Settings add top margin). Status text uses `role="status"`; download progress is a 6px rounded-full bg-secondary track with a bg-primary fill and a tabular-nums percentage.

## Do's and Don'ts

### Do:

- **Do** keep chat headerless; identity and controls live in the 248px sidebar and model state in the composer’s details.
- **Do** collapse the desktop sidebar to zero width and reopen it from the single circular button at left-3 top-3.
- **Do** preserve the measured 36px, 38px, and 40px control variants instead of describing every action as 40px.
- **Do** keep enabled buttons at pointer cursor and disabled buttons at not-allowed.
- **Do** keep source titles and relevance scores on one baseline, with leaf icons center-aligned, and render the strip only when sources exist.
- **Do** reserve Noto Serif for the welcome title and source document titles, while preserving the Server endpoint mono exception.
- **Do** keep light, dark, and system themes and the en/zh-TW locales, with the visible Traditional Chinese label exactly 正體中文.
- **Do** layer surfaces tonally with 1px borders instead of ambient, structural, or hover shadows, and keep the documented focus rings.
- **Do** distinguish canonical design tokens from computed browser values when documenting radius, line height, and single-line control heights.

### Don't:

- **Don't** introduce a top bar or header to host the reopen control, navigation, or model status.
- **Don't** claim the additional 40px coarse-pointer override is implemented or verified until code and coarse-pointer measurements exist.
- **Don't** box assistant prose in cards or bubbles; user messages alone keep the leaf-green bubble.
- **Don't** add ambient, structural, or hover box-shadows, gradients, or extra accent hues beyond leaf, sage, destructive, and warning semantics.
- **Don't** show the source strip when no sources exist, give it a card background or radius, baseline-align its icons, or present synthetic layout as real RAG E2E evidence.
- **Don't** set UI labels, buttons, or body text in the serif stack, and don't erase the documented Server mono exception.
- **Don't** rename the 正體中文 locale label, drop the system theme option, or hard-code per-screen backgrounds instead of the semantic tokens.
