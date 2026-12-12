<div align="center">

# ✦ GTG MTProto Bot Template

**High-throughput Telegram MTProto 2.0 bot template on GTG (Layer 236 / Bot API 9.0–10.5) with isolated AI OAuth and enterprise storage.**

[![Issues](https://img.shields.io/github/issues/SkrudjReal/gtg-bot-template?style=for-the-badge&color=f0abfc&labelColor=19152e)](https://github.com/SkrudjReal/gtg-bot-template/issues)
[![Pull requests](https://img.shields.io/github/issues-pr/SkrudjReal/gtg-bot-template?style=for-the-badge&label=Pull%20requests&color=a5b4fc&labelColor=19152e)](https://github.com/SkrudjReal/gtg-bot-template/pulls)
[![Stars](https://img.shields.io/github/stars/SkrudjReal/gtg-bot-template?style=for-the-badge&color=c4b5fd&labelColor=19152e)](https://github.com/SkrudjReal/gtg-bot-template/stargazers)
[![Forks](https://img.shields.io/github/forks/SkrudjReal/gtg-bot-template?style=for-the-badge&color=a5b4fc&labelColor=19152e)](https://github.com/SkrudjReal/gtg-bot-template/forks)

[Quick start](#quick-start) · [Architecture](#architecture) · [Bot API 10.5](#bot-api-90105--layer-236) · [AI module](#ai-module) · [Report a bug](https://github.com/SkrudjReal/gtg-bot-template/issues/new)

<sub>Go · MTProto 2.0 · Layer 236 · PostgreSQL / MySQL / MongoDB · Redis · Kafka</sub>

</div>

---

Production-ready Go bot template built on [i-execute/GTG](https://github.com/i-execute/GTG). Runs directly over **MTProto 2.0** (no Bot API HTTP middleman) with lock-sharded hot paths, full **Bot API 9.0–10.5** handler coverage, Mini App backend, and an isolated AI OAuth + calibrated decision module.

## Architecture

| | Package | Purpose |
| :--- | :--- | :--- |
| ✦ Engine | `internal/bot` | MTProto 2.0 vault bootstrap, DC migration, zero-Dynamic `tlpack.Object` fast-filter, bounded worker pool |
| ✧ Rich UI | `internal/rich` | Layer 236 `InputRichMessage`, `pageBlockThinking`, `pageBlockTable`, styled keyboards, zero-regex `<tg-emoji>` |
| ◇ Middleware | `internal/middleware` | Default throttling (Memory / Redis), 4096-stripe per-user serializer, admin bypass, panic recovery |
| ◇ AI Module | `internal/ai` | Isolated Codex & AGY OAuth `HOME`, calibrated decisions (Luna / Jev / Gemini / Laya), Gemini Embeddings |
| ◇ Mini App | `internal/webapp` | HMAC-SHA256 `initData` verification, `DeviceStorage`/`SecureStorage` UI, `/healthz`, `/readyz`, `/metrics` |
| ◇ Storage | `internal/storage`, `internal/cache`, `internal/broker` | Pluggable PostgreSQL (`pgx/v5`), MySQL, MongoDB (`mongo-driver/v2`), 64-shard cache / Redis, async batched Kafka |

## Bot API 9.0–10.5 / Layer 236

- **Ephemeral Messages (10.5)**: `ephemeral.sendMessage`, `ephemeral.editMessage`, `ephemeral.deleteMessage`, `/ephemeral`, and `ephemeral: true` group commands.
- **Streaming RichMessage Drafts (10.1–10.3)**: `messages.setTyping` + `inputSendMessageRichMessageDraftAction` (`can_stop`, `keep_on_stop`) with `pageBlockThinking`.
- **Rich Blocks & Keyboards**: `pageBlockTable` (`bordered`/`striped`/`compact`), `textDate`, `textTonAddress`, `textButton` + `richButtonStyle`, `inlineButtonTypeDisabled`, `force_reply`, styled buttons (`primary`/`danger`/`success`).
- **Widgets, Guest Mode & Guard Bot**: `updateBotWidgetQuery` → `messages.setBotWidgetQueryAnswer`, full **Guest Mode** (`handlers_guest.go`: `@bot card`, `@bot chat`, `@bot decide`, `@bot help`, `reference_messages` + `/guest`), `updateBotChatInviteRequester` → `bots.setJoinChatResults`.
- **Bot Settings, Checklists & Stars**: `bots.setBotSettings`, `inputMediaTodo` (`/checklist`), `messages.toggleSuggestedPostApproval`, `updateBotPrecheckoutQuery`.
- **Group Tracking & Inline Commands**: automatic DB persistence on group join/leave/ban plus `peer_type`-aware inline commands (`@bot card`, `@bot chat`, `@bot help`).

> [!IMPORTANT]
> To use **Inline Mode** and **Guest Mode**, enable `/setinline` and **Guest Mode** (Bot Settings → Guest Mode) for your bot in **@BotFather** — or set `BOT_AUTO_CONFIGURE_SETTINGS=true` to attempt automatic activation via Bot API 10.5 `bots.setBotSettings`. On startup the bot checks its Telegram user flags and logs a warning if either mode is still disabled.

## AI module

- **Isolated OAuth `HOME` (`oauth_home.go`, `runner.go`)**: spawns Codex OAuth (`CODEX_HOME`, default `gpt-6-luna` / `medium`) and AGY OAuth (`HOME/.gemini/antigravity-cli`, default `gemini-4-hydrogen-medium` / `medium`) in per-chat isolated directories (`0700`/`0600`) with bounded concurrency and streams tokens directly into Telegram RichMessage drafts (`/ai [codex|agy] <prompt>`).
- **Dynamic CLI Model Discovery (`models.go`)**: `/models [codex|agy|all] [refresh]` queries live models via `codex app-server` (`model/list` JSON-RPC + `models_cache.json` fallback) and `agy models` with TTL caching.
- **Calibrated Decisions (`decision.go`)**: unified client for **Luna**, **Jev** (with kill-switch), **Gemini Decision**, and **Laya** (with SSRF guard) featuring TTL cache, semaphore, and circuit-breaker (`/decide <text>` and Guard Bot).
- **Gemini Embeddings (`embeddings.go`)**: `gemini-embedding-001` (`:embedContent` / `:batchEmbedContents`) + `CosineSimilarity` + bounded `VectorIndex`.

## Quick start

```bash
git clone https://github.com/SkrudjReal/gtg-bot-template.git
cd gtg-bot-template
cp .env.example .env
# Set BOT_TOKEN, TG_API_ID, TG_API_HASH (and optional DB / Redis / Kafka / AI vars)
go test -race ./...
go run ./cmd/bot
```

<details>
<summary>Optional Docker Compose stack (PostgreSQL, MySQL, MongoDB, Redis, Kafka)</summary>

```bash
docker compose --profile postgres --profile redis --profile kafka up -d
```

</details>
