# GPT4All Chat frontend

Vue 3 + TypeScript + Vite frontend for the Wails 3 desktop application. Tailwind CSS v4 supplies the utility layer; the canonical Quiet Herbarium tokens and component rules live in [`../DESIGN.md`](../DESIGN.md).

## Commands

Run these commands from `frontend/`:

```bash
npm ci                         # install the locked dependencies
npm run dev                    # Vite dev server on 127.0.0.1:9245
npm run build                  # vue-tsc + production Vite build
npm run build:dev              # vue-tsc + unminified development build
npx --no-install vue-tsc --noEmit
npm run preview                # preview the built frontend
```

For the complete application, run `wails3 dev` or `wails3 build` from the repository root so the Go services and generated Wails bindings are available. A standalone Vite browser session is useful for layout and computed-style checks, but Wails backend calls are unavailable there; do not treat that session as native inference or RAG E2E evidence.

`WAILS_VITE_PORT` overrides the development port (default `9245`). The Vite config uses `strictPort: true`.

## Source layout

```text
src/
├── App.vue                 # application shell, view routing, chat column, composer
├── main.ts                 # Vue entry point
├── index.css               # semantic CSS variables, Tailwind v4 theme, base/focus styles
├── components/
│   ├── AppSidebar.vue      # brand, history, advanced navigation, theme, language
│   ├── PageShell.vue       # shared advanced-page content column and headings
│   ├── ModelsView.vue      # model catalog, downloads, installed models
│   ├── DocsView.vue        # LocalDocs collections and documents
│   ├── ServerView.vue      # loopback OpenAI-compatible server controls
│   ├── SettingsView.vue    # Go-backed model/server settings
│   └── AppIcon.vue         # inline leaf brand mark
├── composables/useTheme.ts # light/dark/system theme behavior
└── i18n/index.ts           # en and zh-TW dictionaries; visible label 正體中文
```

`bindings/` contains generated Wails bindings; regenerate them through the Wails workflow rather than hand-editing generated output. `public/` contains the self-hosted fonts and icons. `dist/` is generated build output embedded into the native binary.

## State and verification boundaries

- Go SQLite stores chats, messages, LocalDocs data, model paths, server port, and max tokens. Schema migrations are documented in [`../store/README.md`](../store/README.md).
- WebView localStorage stores `gpt4all-chat-theme` and `gpt4all-chat-locale`; these are separate from Go Settings SQLite rows.
- The interface must remain headerless over chat. The sidebar is 248px expanded, collapses to zero on desktop, and becomes an offcanvas drawer below 768px.
- Enabled buttons use `cursor: pointer`; disabled buttons use `cursor: not-allowed`.
- The current reopen button is 36px at widths ≥768px and 40px below 768px. The additional 40px coarse-pointer override is not implemented and must not be documented as complete.
- Real GGUF inference and real RAG-source E2E remain unexercised in the recorded verification runs. See [`../docs/verification-current.md`](../docs/verification-current.md) and [`../docs/evidence/computed-styles-2027-01-01.json`](../docs/evidence/computed-styles-2027-01-01.json).
