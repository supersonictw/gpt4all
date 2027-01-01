# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

Primary users want an everyday local AI assistant for private chat and document question answering on their desktop. Advanced model, document, server, and settings workflows remain available to users who need them, with independent entries subordinate to the everyday chat experience.

## Product Purpose

GPT4All Chat lets people run GGUF language models locally through llama.cpp, chat with them, and ground answers in local documents. Success means a natural, intuitive, high-quality everyday experience—not exposing the underlying machinery. The user explicitly prioritized the best experience and cited Jobs-style product thinking.

## Positioning

The underlying mechanism is local and private: inference runs on the user's machine without cloud API calls and without requiring a GPU. This remains product truth, but the user confirmed that local privacy does not need prominent first-screen emphasis; experience comes first.

## Operating Context

A Wails desktop application used on everyday desktops and laptops. Users manage local GGUF models, hold conversations, index local txt/md/docx/pdf documents, and optionally expose an OpenAI-compatible API bound to 127.0.0.1. Chats, messages, documents, model paths, server port, and max tokens persist in a local SQLite database. Theme and locale preferences persist separately in the WebView's localStorage; they are not Go Settings SQLite rows.

## Capabilities and Constraints

- Preserve chat, model management, LocalDocs, server, and settings capabilities.
- Preserve independent entries for all five areas, with visual hierarchy subordinate to everyday chat.
- Allow workflow and layout reorganization; do not remove advanced functionality.
- The user explicitly rejected the top chat title/workspace bar: chat has no top navigation or title bar. Navigation, theme, and language controls belong in the collapsible left sidebar; advanced pages use content headings.
- Focus-chat mode is user-pinned: the sidebar can collapse to zero width on desktop and dismiss on mobile, leaving one round hamburger button at the upper left of the content area to reopen it. No top bar may be introduced for this control. The current implementation is 36px at widths ≥768px and 40px below 768px; the additional user-pinned 40px coarse-pointer override is a known gap, not a completed feature.
- Buttons use a pointer cursor; disabled buttons use a not-allowed cursor.
- SQLite schema changes use the embedded goose migration provider and the existing `modernc.org/sqlite` driver. GORM and `mattn/go-sqlite3` are intentionally not introduced; see `store/README.md` for authoring, locking, backup, and recovery rules.
- Preserve English and Traditional Chinese switching and light/dark/system themes; the visible Traditional Chinese locale label is user-pinned as 「正體中文」.
- Preserve the existing Go services, bindings, local data, and model files.
- The server binds only to 127.0.0.1 and uses the currently loaded chat model.

## Brand Commitments

- Product name: GPT4All Chat.
- Experience first, with Jobs-style product thinking and restrained presentation of advanced machinery.
- English and Traditional Chinese are both first-class locales.
- The local UI at `/home/supersonic/工作區/Automata/web` is a requested craft and UI reference for the redesign.

## Evidence on Hand

- Product capabilities and local-inference mechanism: `README.md` and the existing Go services.
- Current workflows and copy: `frontend/src/App.vue`, `frontend/src/components/`, and `frontend/src/i18n/index.ts`.
- Requested visual reference: `/home/supersonic/工作區/Automata/web`.
- No external testimonials, benchmarks, marketing claims, or customer evidence are on hand; none may be invented.
- Current computed-style evidence: `docs/evidence/computed-styles-2027-01-01.json`. It is browser layout evidence only; Wails backend services are unavailable in that browser session, and synthetic fixtures are not real inference or RAG E2E evidence.
- Current verification addendum: `docs/verification-current.md`. Historical values in `.impeccable/review/verification.json` are retained as timestamped history, not rewritten to look current.
- Asset scope and remaining packaging gaps: `docs/asset-provenance-status.md` and `.impeccable/asset-provenance.json`.

## Verification Boundaries

Real GGUF inference and real RAG-source rendering have not been exercised. The source-strip and chip layout fixtures are synthetic. The additional 40px coarse-pointer reopen behavior is not implemented; a 1440px touch context measured `pointer: coarse = true` with a 36px button on 2027-01-01. These limitations must remain visible in review claims and release notes.

## Product Principles

- Everyday chat and document assistance come before machinery.
- Best experience and intuitive operation take priority over exposing configuration.
- Advanced capabilities remain complete and reachable without competing for attention.
- Local models, documents, conversations, and settings remain under the user's control.
- Language and theme preferences remain persistent and easy to change.
