<h1 align="center">GPT4All Chat</h1>

<p align="center">
  Local LLM chat, rewritten with Wails 3
</p>

<p align="center">
  <a href="https://github.com/supersonictw/gpt4all">Repository</a> &bull; <a href="#build-from-source">Build from Source</a> &bull; <a href="#features">Features</a> &bull; <a href="#known-limitations">Known Limitations</a>
</p>

<p align="center">
  GPT4All Chat runs large language models (LLMs) privately on everyday desktops & laptops.
</p>
<p align="center">
  No API calls or GPUs required - a Go backend binds <a href="https://github.com/ggml-org/llama.cpp">llama.cpp</a> via cgo as the inference core, with a Vue 3 + TypeScript + Vite + Tailwind CSS v4 frontend.
</p>

## Download Links

Installers are produced locally with `wails3 package` and will be published as [GitHub Release assets](https://github.com/supersonictw/gpt4all/releases):

<p>
  &mdash; <a href="https://github.com/supersonictw/gpt4all/releases">Linux: AppImage / deb / rpm / Arch pkg.tar.zst</a> &mdash;
</p>
<p>
  &mdash; Windows / macOS: cross-platform packaging is configured, installers not yet tested &mdash;
</p>

<p>
  The Linux builds require gtk4 and webkitgtk-6.0 at runtime. The verified Linux build is x86-64 only (no ARM).
</p>

## Build from Source

### Prerequisites

- Go 1.26+
- Node.js 24+
- wails3 CLI (v3.1.0+)
- CMake 3.31+ (for the llama.cpp static build)
- Linux: gtk4 and webkitgtk-6.0 development packages

```bash
git clone https://github.com/supersonictw/gpt4all.git
cd gpt4all
git submodule update --init --recursive
./scripts/build-llama.sh   # build the llama.cpp static libraries (prerequisite for the cgo inference bridge)
wails3 dev                 # development mode (hot reload)
wails3 build               # build, produces bin/gpt4all-chat
wails3 package             # produce installers in bin/ (Linux: AppImage / deb / rpm / pkg.tar.zst)
```

CLI inference verification without the GUI:

```bash
go run ./cmd/poc -model /path/to/model.gguf -prompt "Hello" -n 64
```

## Features

- **Inference**: GGUF models load through the cgo bridge; conversations are formatted with the model's built-in chat template; tokens stream to the frontend
- **Core chat**: multi-chat management, message persistence in SQLite (survives restarts)
- **Model management**: gpt4all catalog browsing (models3.json), streaming downloads with sha256/md5 verification + progress events, delete, load
- **LocalDocs RAG**: txt/md/docx/pdf parsing, chunking, embedding (llama.cpp mean pooling), vector retrieval, source citation
- **Tool calling**: built-in tools (get_current_time, word_count) invoked as `<tool_call>` JSON and executed in a loop
- **Server mode**: OpenAI-compatible API (GET /v1/models, POST /v1/chat/completions, POST /v1/completions), listening on 127.0.0.1 only (default port 8080)
- **Settings / i18n / themes**: model paths, server port, and max tokens persist in Go SQLite; theme and locale persist in WebView localStorage; English / Traditional Chinese switching; light / dark / system themes
- **Migrations**: embedded [goose](https://github.com/pressly/goose) migrations with checked legacy baselining, locking, and verified backups; see [`store/README.md`](store/README.md)

## Release History

- **Phase 5**: settings, i18n (en/zh-TW), themes, cross-platform packaging
- **Phase 4**: tool calling and OpenAI-compatible server
- **Phase 3**: LocalDocs RAG with source citation
- **Phase 2**: model catalog, download with hash verification
- **Phase 1**: core chat with SQLite persistence
- **Phase 0**: cgo inference bridge PoC (historical report: 56 tok/s on SmolLM2-135M; not re-verified in the current documented runs, so not current E2E evidence)
- **Skeleton**: Wails 3 + Vue 3 + Tailwind CSS v4 project scaffold

## System Architecture

```
gpt4all-chat/
├── main.go              # Wails application entry point (window, service registration, events)
├── chat_service.go      # ChatService: chat management, message persistence, token streaming events
├── store/               # SQLite persistence + embedded goose migrations (chats / messages / collections / documents / chunks / settings)
├── inference/           # cgo inference bridge (llama.cpp extended batch API)
├── cmd/poc/             # CLI inference verification tool (no GUI)
├── third_party/
│   └── llama.cpp/       # git submodule (inference core, MIT)
├── scripts/
│   └── build-llama.sh   # llama.cpp static library build script
├── models/              # model catalog (models3.json) + download (hash verification)
├── model_service.go     # ModelService: catalog / download / delete / installed list
├── localdocs_service.go # LocalDocsService: document indexing / vector retrieval
├── docparse/            # document parsing (txt/md/docx/pdf)
├── rag/                 # chunking, cosine similarity, RAG prompt assembly
├── tools/               # tool calling (registry, parser, loop)
├── server_service.go    # ServerService: OpenAI-compatible HTTP API
├── settings_service.go  # SettingsService: Go SQLite model/server settings (theme/locale use WebView localStorage)
├── frontend/            # Vue 3 + TS + Vite + Tailwind v4 frontend
│   ├── src/
│   │   ├── App.vue      # application shell, view routing, chat layout, and composer
│   │   ├── components/  # AppSidebar (navigation/history/theme/language) + Models / Docs / Server / Settings views
│   │   ├── i18n/        # en + zh-TW dictionaries
│   │   ├── composables/ # useTheme (light/dark/system)
│   │   └── index.css    # Tailwind v4 theme tokens (CSS variables + @theme inline)
│   ├── bindings/        # TS bindings auto-generated by wails3
│   └── dist/            # frontend build output (embedded into the binary)
├── build/               # Wails build configuration
└── bin/                 # compiled output (gitignored)
```

## Configuration

**Data directory**

- `GPT4ALL_CHAT_DATA_DIR` — override the data directory (default `$XDG_DATA_HOME/gpt4all-chat`, or `~/.local/share/gpt4all-chat` when unset); the SQLite database `gpt4all-chat.db` and downloaded models under `models/` live there

**Development**

- `WAILS_VITE_PORT` — dev server listen port (default `9245`)

**Testing**

- `GPT4ALL_CHAT_TEST_MODEL` — path to a GGUF model; the inference / chat / LocalDocs / server test suites skip unless this is set

**Settings (persisted in Go SQLite, editable in the Settings view)**

- `chatModelPath` / `embeddingModelPath` — model files used for chat and embeddings
- `serverPort` — OpenAI-compatible server port (default `8080`)
- `maxTokens` — default completion length (default `256`)

**Appearance preferences (persisted separately in WebView localStorage)**

- `gpt4all-chat-theme` — `light`, `dark`, or `system`
- `gpt4all-chat-locale` — `en` or `zh-TW`; the visible Traditional Chinese label is exactly `正體中文`

These WebView values are not rows in the Go Settings SQLite table. See `docs/verification-current.md` for the verified storage paths and evidence boundaries.

## Documentation

- [`DESIGN.md`](DESIGN.md) — canonical Quiet Herbarium tokens, component anatomy, and known gaps
- [`PRODUCT.md`](PRODUCT.md) — product scope, constraints, and evidence boundaries
- [`frontend/README.md`](frontend/README.md) — frontend commands and source layout
- [`store/README.md`](store/README.md) — goose migration authoring, locking, backup, and recovery runbook
- [`docs/verification-current.md`](docs/verification-current.md) — dated current verification addendum
- [`docs/asset-provenance-status.md`](docs/asset-provenance-status.md) — asset provenance scope and packaging gaps

## Known Limitations

- Chat templates are limited to llama.cpp's built-in template list (not arbitrary jinja)
- Tool calling depends on the model's ability to follow the output format; small models may be unstable
- Not yet implemented: code interpreter (sandboxed code execution), xlsx parsing, full Discover sorting UI, Windows/macOS installer testing
- The additional 40px coarse-pointer reopen-button override is not implemented; current sizing is viewport-based (36px at widths ≥768px, 40px below 768px)
- Real GGUF inference and real RAG-source E2E have not been exercised in the documented verification runs; synthetic layout fixtures are not E2E evidence
- Shipping-raster provenance is incomplete: the build scan reports 15 rasters with 14 missing from the scoped sidecar; see `docs/asset-provenance-status.md`

## Contributing

GPT4All Chat welcomes contributions, involvement, and discussion from the open source community!
Please check the existing issues and PRs to avoid duplicate work, and follow the repository's commit conventions.

## License

MIT. This project is a rewrite of [gpt4all](https://github.com/nomic-ai/gpt4all) (MIT License); the inference core binds [llama.cpp](https://github.com/ggml-org/llama.cpp) (MIT License). The copyright and license notices of each project must be retained when those components are used.

> (c) Star Inc.
