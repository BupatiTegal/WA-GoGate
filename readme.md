<!-- markdownlint-disable MD041 -->
<!-- markdownlint-disable-next-line MD033 -->
<div align="center">
  <!-- markdownlint-disable-next-line MD033 -->
  <img src="gallery/wagagate.png" alt="WA GoGate Logo" width="220" height="220">

## WA GoGate — Your WhatsApp, Through One Gate

**WA GoGate** is a fast, lightweight WhatsApp API gateway written in Go. Pair one or many
WhatsApp accounts, then send messages, media, stickers and sticker packs, post to channels,
and automate the busywork — all through a clean REST API or an MCP server your AI agents can
drive directly. One small binary, modest memory use, no browser automation, no phone tethered
to your server.

[![Release](https://img.shields.io/github/v/release/BupatiTegal/WA-GoGate)](https://github.com/BupatiTegal/WA-GoGate/releases/latest)
[![Build Image](https://github.com/BupatiTegal/WA-GoGate/actions/workflows/build-docker-image.yaml/badge.svg)](https://github.com/BupatiTegal/WA-GoGate/actions/workflows/build-docker-image.yaml)
[![Binary Release](https://github.com/BupatiTegal/WA-GoGate/actions/workflows/release.yml/badge.svg)](https://github.com/BupatiTegal/WA-GoGate/actions/workflows/release.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](./LICENCE.txt)

</div>

## Why WA GoGate

- **Multi-device by design** — run several WhatsApp accounts on one server; pick the sender
  per request with the `X-Device-Id` header.
- **REST + MCP in one binary** — a full HTTP API for your apps, and a Model Context Protocol
  endpoint so AI agents can operate WhatsApp with the same capabilities.
- **Sticker packs, first-class** — send 1–60 stickers as a single addable pack (static or
  animated), to chats and to channels, with cover art, publisher metadata, and scheduling.
- **Channels included** — follow channels, read their messages, download their media, and
  publish text and sticker packs to channels you administer.
- **Status automation** — optionally view every new contact status the moment it arrives,
  and react ❤️ to it, with two settings (`WHATSAPP_AUTO_VIEW_STATUS`,
  `WHATSAPP_AUTO_LOVE_STATUS`). Regular chats are never touched.
- **Scheduled sends** — one-off or repeating (daily, weekly, monthly), durable across
  restarts, with retry semantics that never double-send under a fresh message id.
- **Webhooks with signatures** — HMAC-SHA-256 signed events, per-device webhook URLs and
  event filters.
- **Small footprint** — a single Go binary (ARM and AMD64), SQLite storage, and efficient
  memory use; happy on a Raspberry Pi or a modest VPS.

## Quick start

**Docker (recommended):**

```bash
docker volume create wagagate-storages
docker volume create wagagate-statics
docker run --detach \
  --publish 3000:3000 \
  --name wa-gogate \
  --restart always \
  --volume wagagate-storages:/app/storages \
  --volume wagagate-statics:/app/statics \
  ghcr.io/bupatitegal/wa-gogate:latest \
  rest
```

**Binary:** download from the [releases page](https://github.com/BupatiTegal/WA-GoGate/releases/latest),
then run `./wa-gogate rest`.

**From source:**

```bash
git clone https://github.com/BupatiTegal/WA-GoGate
cd WA-GoGate/src
go build -o wa-gogate .
./wa-gogate rest
```

Then open `http://localhost:3000`, pair your WhatsApp account by scanning the QR code (or with
a pairing code), and start sending. See [How to use](#how-to-use) for Docker Compose,
production setups, and cross-compiling.

> **Secure your gateway.** Before exposing WA GoGate beyond your own machine, set Basic Auth
> credentials (`APP_BASIC_AUTH` or `--basic-auth`) with a strong, unique password, and serve
> it over HTTPS (for example behind a reverse proxy). Never commit `.env` files, session
> databases, or credentials to version control — WA GoGate's `.gitignore` already excludes
> them; keep it that way.

## WA GoGate extras

WA GoGate builds on a battle-tested WhatsApp gateway core and adds the pieces channel and
sticker workflows need:

- **Sticker-pack sending** — `POST /send/sticker-pack` converts images and GIFs into a
  WhatsApp sticker pack (512×512 WebP, animated GIFs preserved), uploads the pack thumbnail
  WhatsApp requires, and delivers packs that render correctly in chats *and* channels.
- **Channel publishing** — post text and sticker packs to WhatsApp channels by JID, with
  read-back verification through `/newsletter/messages` and media download-back.
- **Automatic status view & love** — `--auto-view-status` marks each incoming contact status
  as viewed; `--auto-love-status` also reacts ❤️. Both are off by default, status-only, and
  log every action.
- **Vendored, patched whatsmeow** — the whatsmeow library lives under
  `third_party/whatsmeow` with the small patch sticker-pack channel sends require
  (sticker-pack media type, pack thumbnails, media-key uploads), so the repository builds
  exactly as cloned.

## Documentation

- [OpenAPI](./docs/openapi.yaml) — the machine-readable REST contract.
- [Webhook payloads](./docs/webhook-payload.md) — event schemas and signing.
- [Experimental interactive messages](./docs/interactive-messages.md) — native-flow buttons,
  location requests, and image carousels.
- [MCP OAuth](./docs/mcp-oauth.md), [Chatwoot](./docs/chatwoot.md), [Neon](./docs/neon.md),
  and [media storage](./docs/media-storage.md) — integration and operations guides.
- The [upstream documentation](https://gowa-docs.mintlify.site/) remains a useful reference
  for the shared gateway core (setup, authentication, device management, webhooks). Check
  `GET /app/info` and the release notes when using a pinned binary or image tag.

## Downloads

- [Latest release](https://github.com/BupatiTegal/WA-GoGate/releases/latest) — binaries for
  Linux, macOS, and Windows (ARM and AMD64).
- [GitHub Container Registry](https://github.com/BupatiTegal/WA-GoGate/pkgs/container/wa-gogate)
  — `ghcr.io/bupatitegal/wa-gogate`.

## Acknowledgements

WA GoGate stands on excellent open-source work. Heartfelt thanks to
[GOWA](https://github.com/aldinokemal/go-whatsapp-web-multidevice) by aldinokemal, whose
gateway core this project forks and extends, and to
[whatsmeow](https://github.com/tulir/whatsmeow) by tulir, the WhatsApp protocol library that
makes all of this possible. If WA GoGate saves you time, consider supporting the upstream
projects too.

<a href="https://www.navicat.com">
  <img src="gallery/navicat.png" alt="Supported by Navicat" width="200">
</a>

## Breaking Changes

| Version | Area | Change |
| --- | --- | --- |
| v6 | CLI | Use `./wa-gogate rest` for REST. This version used `./whatsapp mcp` for standalone MCP. |
| v7 | Binaries | GoReleaser builds are available from the [GitHub releases](https://github.com/BupatiTegal/WA-GoGate/releases/latest). |
| v8 | Multi-device API | Manage WhatsApp accounts under `/devices`. For device-scoped REST calls, use the `X-Device-Id` header or the `device_id` query parameter. A single registered device is selected by default. |
| v8 | WebSocket | Connect to `/ws?device_id=<id>`. When Basic Auth is enabled, append `&authorization=<base64(user:pass)>` over TLS because the credential is visible in the URL. Dashboard events are broadcast to all authenticated subscribers. Use per-device webhooks for integrations that require account isolation. |
| v8 | Remote UI | CORS allows the `Authorization` and `X-Device-Id` headers, so a standalone UI can call the API from another origin. `GET /app/info` exposes the version and media limits. |
| v8 | Webhooks | Payloads include a top-level `device_id` identifying the device that received the event. |
| v9 | MCP | Run `./wa-gogate rest` for both REST and MCP. MCP is available at `/mcp`. See the [MCP migration guide](#mcp-server-model-context-protocol). |
| v9 | Web dashboard | The server downloads the latest dashboard release at startup, verifies its SHA-256 digest, caches it under `storages/ui/`, and serves it at `/`. See [Web dashboard](#web-dashboard) for `APP_UI_*` settings, pinning, and offline deployment. |

## Features

- Send WhatsApp messages through the HTTP API. See [docs/openapi.yaml](./docs/openapi.yaml) for details.
- **MCP (Model Context Protocol) server support** — Integrate with AI agents and tools using a standardized protocol.
- **Optional MCP OAuth 2.1** — Connect remote MCP clients that cannot supply a Basic Auth header. See
  [MCP OAuth](./docs/mcp-oauth.md).
- Mention users in message text and image, video, or file captions:
  - `@phoneNumber`
  - Example: `Hello @628974812XXXX, @628974812XXXX`
- **Ghost mentions (mention all)** — Mention group participants without showing `@phone` in the message text.
  - Pass phone numbers in the `mentions` field to mention users without a visible `@` in the message.
  - Use the special keyword `@everyone` to automatically mention all group participants.
- Post WhatsApp status updates.
- Mark incoming audio messages and voice notes as played.
- **Scheduled sends** — Schedule supported send types once or on a daily, weekly, or monthly repeat.
  - Add `scheduled_at` (RFC3339) and `timezone` (IANA) to a send request; `recurrence`, `weekdays`, `day_of_month`,
    `end_at`, and `occurrence_limit` control repeats.
  - Schedules survive restarts and wait for an offline device; list, pause, resume, or cancel them at
    `/send/schedules`.
  - A failed occurrence is retried under the same WhatsApp message id, so a send whose acknowledgment was lost is not
    retried under a fresh identity. Poll retries also reuse the persisted secret. New-protocol occurrences
    interrupted by a restart resume the same way; legacy attempts with unknown outcomes are skipped or failed.
    This does not guarantee exactly-once delivery.
- **Newsletter channels** — Follow or unfollow channels, fetch metadata by JID or invite, query the channel directory, and download channel media.
  - Read messages with `/newsletter/messages`, refresh counters with `/newsletter/message-updates`, and manage renewable live counter subscriptions with `/newsletter/live-updates`.
  - Live subscriptions are in memory. Subscribe again after a server restart; counter events arrive as `newsletter.message` webhooks.
- **Server metrics** — Authenticated `GET /app/metrics` reports process, memory, disk, device counts, and storage metadata without a device header. It returns JSON, not Prometheus text.
- **Contact presence** — `POST /user/presence/subscribe` subscribes to a contact's online/offline updates, delivered through the `presence` webhook event. Sending your own presence remains under `/send/presence`.
- **Avatar errors** — `GET /user/avatar` distinguishes `404 AVATAR_NOT_SET` from `403 AVATAR_HIDDEN`. Use the error code before invalidating a cached image.
- **Send stickers** — Automatically convert images to WebP sticker format.
  - Supports JPG, JPEG, PNG, WebP, and GIF files or URLs. Single-frame GIFs produce static stickers.
  - Animated GIFs require FFmpeg and webpmux. WA GoGate uses the system packages in `/usr/bin` on Linux and the standard Homebrew bin directory on macOS. For native Windows or custom installations, set `WAGOGATE_STICKER_FFMPEG_PATH` and `WAGOGATE_STICKER_WEBPMUX_PATH` to the absolute paths of the respective executables (the legacy `GOWA_STICKER_*` names are still honored when the new names are unset). On Unix, only the owner may have write access to each resolved executable and its containing directory. WA GoGate fits each frame on a transparent 512×512 canvas and preserves frame timing. GIF delays shorter than 20 ms use the usual 100 ms playback delay. Input is limited to 300 frames, 40 million cumulative canvas pixels, and the configured image size. The animated WebP limits below apply to the result.
  - Automatically resizes images to 512×512 pixels.
  - Preserves transparency in PNG images.
  - **Animated WebP stickers** are supported but must meet WhatsApp requirements:
    - Exactly **512×512 pixels**.
    - Less than **500 KB**.
    - No more than **10 seconds** long.
    - If an animated sticker does not meet these requirements, resize it before uploading with a tool such as
      [ezgif.com](https://ezgif.com/resize).
- **Send sticker packs** — `POST /send/sticker-pack` (or MCP `whatsapp_send` with `type: "sticker_pack"`) sends 1–60 stickers as one pack the recipient can add.
  - Stickers come from repeated `stickers` files and/or `sticker_urls`; each is converted to a 512×512 WebP with the same rules as single stickers (animated stickers keep their animation). `cover`/`cover_url` sets the pack tray icon (default: first sticker), and `name`, `publisher`, `description`, `caption`, per-sticker `emojis`, and `pack_id` are optional.
  - Packs can be scheduled like other sends (`scheduled_at`); the response includes `sticker_pack_id` and `sticker_count`.
- Compress images before sending.
- Compress videos before sending.
- Customize the OS name shown as the linked device name in WhatsApp:
  - `--os=Chrome` or `--os=MyApplication`
- Basic Auth with multiple credentials:
  - `--basic-auth=kemal:secret,toni:password,userName:secretPassword`
  - Short form: `-b=kemal:secret,toni:password,userName:secretPassword`
- Subpath deployment support:
  - `--base-path="/gowa"` allows deployment under a path such as `/gowa`.
- Customizable port and debug mode:
  - `--port 8000`
  - `--debug true`
- Automatic replies to incoming messages:
  - `--autoreply="Don't reply to this message"`
- Automatically mark incoming messages as read:
  - `--auto-mark-read=true`
- Automatically view and love incoming contact statuses:
  - `--auto-view-status=true` marks each new status as viewed (statuses only; regular chats are untouched).
  - `--auto-love-status=true` also reacts ❤️ to each new status (love implies view).
- Automatically download media from incoming messages:
  - `--auto-download-media=false` disables automatic media downloads (default: `true`).
  - See [Media storage and cleanup](./docs/media-storage.md) for storage locations and manual retention commands.
- Ignore downloading status media:
  - `--ignore-status-media=true` disables downloading status media (default: `false`).
- Automatically reject incoming calls:
  - `--auto-reject-call=true` or `WHATSAPP_AUTO_REJECT_CALL=true` (see
    [Webhook Payload](./docs/webhook-payload.md#call-events) for call events).
- Configurable presence on connect:
  - `--presence-on-connect=unavailable` or `WHATSAPP_PRESENCE_ON_CONNECT=unavailable`
  - `available` — Mark the account as online (suppresses phone notifications).
  - `unavailable` — Register the push name without going online (default; preserves phone notifications).
  - `none` — Skip presence entirely (the push name is not registered, so contacts may see `-` as the name).
- Full message history on pairing:
  - `--full-history-sync=true` or `WHATSAPP_FULL_HISTORY_SYNC=true` asks the phone for the full history when a device
    pairs (new pairings only). `--full-history-days` / `WHATSAPP_FULL_HISTORY_DAYS` and `WHATSAPP_FULL_HISTORY_SIZE_MB`
    bound the request.
- Daily presence pulse:
  - `--presence-pulse-enabled=true` or `WHATSAPP_PRESENCE_PULSE_ENABLED=true` (default: `true`).
  - `--presence-pulse-interval=24h` controls how often each connected device is pulsed.
  - `--presence-pulse-duration=5m` controls how long the account stays `available` before returning to `unavailable`.
- Webhooks for received messages and other events:
  - `--webhook="http://yourwebhook.site/handler"`
  - Short form: `-w="http://yourwebhook.site/handler"`
  - See [Webhook Payload Documentation](./docs/webhook-payload.md) for details.
- **Per-device webhooks** — Each device can have its own webhook URL and event filters.
  - Set via API: `PATCH /devices/:device_id/webhook` with `{"webhook_url": "https://device-webhook.site/handler"}`.
  - Get via API: `GET /devices/:device_id/webhook`.
  - When a device has a custom webhook, events for that device are sent to the device-specific URL.
  - When no device webhook is set, events fall back to the global webhook (`--webhook`).
  - Set `webhook_url` to an empty string with `PATCH` to clear it and use the global webhook.
  - Set `WHATSAPP_WEBHOOK_DEVICE_MERGE_GLOBAL=true` (or `--webhook-device-merge-global=true`) to make a
    device webhook an addition instead of a replacement: the global `--webhook` URLs still receive the
    device's events (signed with the global secret, filtered by `WHATSAPP_WEBHOOK_EVENTS`) while the
    device URL keeps its own secret and event filter.
- **Webhook signatures** — Webhook requests include an HMAC-SHA-256 signature in the `X-Hub-Signature-256`
  header. Set a private key with `--webhook-secret` or `WHATSAPP_WEBHOOK_SECRET`. The old published
  default `secret` is not used. If no secret is configured, the process generates a random key and
  logs a warning; that key changes on restart, so receivers should not rely on it.

  Generate a stable key once, for example with `openssl rand -hex 32`, and set it with:
  - `--webhook-secret="<generated key>"`
- **Webhook payload documentation** — For detailed schemas, security implementation, and integration examples,
  see [Webhook Payload Documentation](./docs/webhook-payload.md).
- **Webhook event filtering** — Filter which events are forwarded to your webhook with:
  - `--webhook-events="message,message.ack"` (a comma-separated list), or
  - `WHATSAPP_WEBHOOK_EVENTS=message,message.ack`.

  **Available Webhook Events:**

  | Event                | Description                                   |
  |----------------------|-----------------------------------------------|
  | `message`            | Text, media, contact, location messages       |
  | `message.reaction`   | Emoji reactions to messages                   |
  | `message.revoked`    | Deleted/revoked messages                      |
  | `message.edited`     | Edited messages                               |
  | `message.ack`        | Delivery and read receipts                    |
  | `message.deleted`    | Messages deleted for the user                 |
  | `presence`           | Contact online/offline changes after presence subscription |
  | `chat_presence`      | Typing and recording indicators from contacts |
  | `group.participants` | Group member join/leave/promote/demote events |
  | `group.info`         | Group name (subject) changed                  |
  | `group.joined`       | You were added to a group                     |
  | `label.edit`         | WhatsApp label metadata changed               |
  | `label.association`  | Label applied to or removed from a chat       |
  | `newsletter.joined`  | You subscribed to a newsletter/channel        |
  | `newsletter.left`    | You unsubscribed from a newsletter            |
  | `newsletter.message` | Live counter updates from an active `/newsletter/live-updates` subscription |
  | `newsletter.mute`    | Newsletter mute setting changed               |
  | `call.offer`         | Incoming call received                        |
  | `device.logged_out`  | The device was logged out, with the reason    |
  | `device.temporary_ban` | WhatsApp temporarily banned the account     |
  | `device.reachout_timelock` | WhatsApp restricted starting new chats  |

  If this setting is empty, all events are forwarded.
- **Webhook JID filtering**

  You can skip events for specific chats or senders (for example, mute all groups) before they are forwarded:
  - `--webhook-ignore-jids="@g.us,628123456789@s.whatsapp.net"` (a comma-separated list), or
  - `WHATSAPP_WEBHOOK_IGNORE_JIDS=@g.us`.
  - Supports the `@g.us` / `@s.whatsapp.net` / `@lid` wildcards (match a whole address space) and exact JIDs.
  - This filters by conversation or sender and is independent of `--webhook-events`, which filters by event type.
    The Chatwoot integration has a separate `CHATWOOT_IGNORE_JIDS` setting.
- **Webhook TLS configuration**

  If you encounter TLS certificate verification errors when using webhooks (e.g., with Cloudflare tunnels or self-signed
  certificates):

  ```text
  tls: failed to verify certificate: x509: certificate signed by unknown authority
  ```

  You can disable TLS certificate verification with:
  - `--webhook-insecure-skip-verify=true`, or
  - `WHATSAPP_WEBHOOK_INSECURE_SKIP_VERIFY=true`.

  **Security Warning**: This option disables TLS certificate verification and should only be used in:
  - Development or testing environments.
  - Internal networks with self-signed certificates.

  A Cloudflare tunnel does not make an unverified outbound TLS connection safe.
  **For production environments**, use a valid TLS certificate (for example, from Let's Encrypt) instead of
  disabling verification.

## Configuration

To store WhatsApp sessions and keys in managed PostgreSQL, follow the [Neon setup guide](./docs/neon.md).

Configuration is initialized from flags, then most environment settings are applied.
A set environment value can therefore override the matching flag. The `.env` file
only fills variables not already set in the process environment.

Explicit flags win for MCP OAuth settings, `--allow-unauthenticated`,
`--trusted-origins`, `--chatwoot-webhook-allow-unsigned`,
`--webhook-all-device-receipts`, and `--timezone`. Configure each option in one place to avoid
conflicting values. For example, `WHATSAPP_WEBHOOK_INSECURE_SKIP_VERIFY=true`
overrides `--webhook-insecure-skip-verify=false`.

### Environment Variables

To use environment variables:

1. From the repository root, copy the example file: `cp src/.env.example src/.env`.
2. Update the values in `src/.env` as needed.
3. Alternatively, set the same variables in the process environment.

#### Available Environment Variables

| Variable                                | Description                                                   | Default                                      | Example                                       |
|-----------------------------------------|---------------------------------------------------------------|----------------------------------------------|-----------------------------------------------|
| `APP_PORT`                              | Application port                                              | `3000`                                       | `APP_PORT=8080`                               |
| `APP_HOST`                              | Host address to bind the server                               | `0.0.0.0`                                    | `APP_HOST=127.0.0.1`                          |
| `APP_DEBUG`                             | Enable debug logging (request paths and protocol traces can include phone numbers and device IDs) | `false`                                      | `APP_DEBUG=true`                              |
| `APP_OS`                                | Full name for newly linked devices (`--os` overrides env)      | `WA GoGate <version>` when empty                  | `APP_OS=MyApp`                                |
| `APP_TIMEZONE`                          | IANA timezone for chat, message and newsletter timestamps in REST and MCP responses, as RFC3339 with that offset. `TZ` is not used; storage, webhooks and other responses stay in UTC. Flag: `--timezone` | `UTC`                                        | `APP_TIMEZONE=Europe/Paris`                   |
| `APP_BASIC_AUTH`                        | Basic authentication credentials. Required for a non-loopback bind, with a username and password in every entry; loopback stays open for local dev | -                             | `APP_BASIC_AUTH=user1:pass1,user2:pass2`      |
| `APP_ALLOW_UNAUTHENTICATED`             | Expose the API with no Basic Auth on a non-loopback bind (insecure; for reverse proxies) | `false`                       | `APP_ALLOW_UNAUTHENTICATED=true`              |
| `APP_TRUSTED_ORIGINS`                   | Extra browser origins for state-changing requests (request host and specific CORS origins are included). A reverse proxy that rewrites `Host` needs `proxy_set_header Host $host`, or `APP_TRUSTED_PROXIES` with `X-Forwarded-Host`, or the public origin listed here. App and extension origins such as `capacitor://localhost` are matched as written. `null` is never trusted: gowa-ui opened from a `file://` URL cannot make changes or open `/ws`, so serve it from gowa (the default) or from an http(s) origin listed here | -          | `APP_TRUSTED_ORIGINS=https://ui.example.com`  |
| `APP_BASE_PATH`                         | Base path for subpath deployment                              | -                                            | `APP_BASE_PATH=/gowa`                         |
| `APP_TRUSTED_PROXIES`                   | Trusted proxy IP ranges for reverse proxy                     | -                                            | `APP_TRUSTED_PROXIES=0.0.0.0/0`               |
| `APP_CORS_ALLOWED_ORIGINS`              | Allowed CORS origins (any origin when empty). A wildcard (`*`, the default) does not authorize state-changing requests or `/ws`; a dashboard on a separate origin must be listed in `APP_TRUSTED_ORIGINS` or here as a specific origin | -                                            | `APP_CORS_ALLOWED_ORIGINS=https://ui.example.com` |
| `APP_UI_ENABLED`                        | Serve the downloaded gowa-ui dashboard                        | `true`                                       | `APP_UI_ENABLED=false`                        |
| `APP_UI_AUTO_UPDATE`                    | Download and periodically refresh the latest dashboard        | `true`                                       | `APP_UI_AUTO_UPDATE=false`                    |
| `APP_UI_REPO`                           | GitHub repository containing gowa-ui releases                 | `aldinokemal/gowa-ui`                        | `APP_UI_REPO=my-org/gowa-ui`                  |
| `APP_UI_ASSET_NAME`                     | Dashboard release asset filename                              | `gowa-ui.html`                               | `APP_UI_ASSET_NAME=gowa-ui.html`              |
| `APP_UI_UPDATE_INTERVAL`                | Interval between dashboard update checks                      | `3h`                                         | `APP_UI_UPDATE_INTERVAL=6h`                   |
| `APP_UI_GITHUB_TOKEN`                   | Optional GitHub token for a higher API rate limit             | -                                            | `APP_UI_GITHUB_TOKEN=github_pat_xxx`          |
| `APP_UI_ASSET_SHA256`                   | Optional SHA-256 pin for the dashboard asset                  | -                                            | `APP_UI_ASSET_SHA256=<hex-digest>`            |
| `MCP_ENABLED`                           | Serve the streamable HTTP MCP endpoint at `/mcp`              | `true`                                       | `MCP_ENABLED=false`                           |
| `MCP_OAUTH_ENABLED`                     | Enable OAuth 2.1 authentication for MCP                       | `false`                                      | `MCP_OAUTH_ENABLED=true`                      |
| `MCP_OAUTH_ISSUER_URL`                  | Public HTTPS OAuth issuer URL                                 | -                                            | `MCP_OAUTH_ISSUER_URL=https://gowa.example.com` |
| `MCP_OAUTH_RESOURCE_URL`                | Optional canonical public MCP URL                             | Derived from issuer and base path            | `MCP_OAUTH_RESOURCE_URL=https://gowa.example.com/mcp` |
| `MCP_OAUTH_DB_URI`                      | SQLite URI for OAuth clients, codes, and token hashes         | `file:storages/oauth.db`                     | `MCP_OAUTH_DB_URI=file:storages/oauth.db`     |
| `DB_URI`                                | Database connection URI. A Postgres URI without `sslmode` (or `PGSSLMODE`) uses `verify-full` for remote hosts and `disable` for loopback targets (`localhost`, `127.0.0.1`, `::1`) or unix sockets; set `sslmode=require` to keep unverified TLS. | `file:storages/whatsapp.db` | `DB_URI=postgres://user:pass@host/db` |
| `DB_KEYS_URI`                           | Optional database URI for encryption/session key cache. Leave blank to use `DB_URI`; avoid in-memory storage in production because restarts can lose WhatsApp session state. A Postgres URI gets the same `sslmode` default as `DB_URI`. | - | `DB_KEYS_URI=file:storages/whatsapp-keys.db?_foreign_keys=on` |
| `CHAT_STORAGE_MAX_OPEN_CONNS`           | Maximum concurrent SQLite connections for chat storage        | `5`                                          | `CHAT_STORAGE_MAX_OPEN_CONNS=10`              |
| `WHATSAPP_AUTO_REPLY`                   | Auto-reply message                                            | -                                            | `WHATSAPP_AUTO_REPLY="Auto reply message"`    |
| `WHATSAPP_AUTO_MARK_READ`               | Auto-mark incoming messages as read                           | `false`                                      | `WHATSAPP_AUTO_MARK_READ=true`                |
| `WHATSAPP_AUTO_VIEW_STATUS`             | Auto-mark incoming contact statuses as viewed                 | `false`                                      | `WHATSAPP_AUTO_VIEW_STATUS=true`              |
| `WHATSAPP_AUTO_LOVE_STATUS`             | Auto-react ❤️ to incoming contact statuses (implies view)     | `false`                                      | `WHATSAPP_AUTO_LOVE_STATUS=true`              |
| `WHATSAPP_AUTO_DOWNLOAD_MEDIA`          | Auto-download media from incoming messages                    | `true`                                       | `WHATSAPP_AUTO_DOWNLOAD_MEDIA=false`          |
| `WHATSAPP_IGNORE_STATUS_MEDIA`          | Ignore downloading status media (status@broadcast)            | `false`                                      | `WHATSAPP_IGNORE_STATUS_MEDIA=true`           |
| `WHATSAPP_AUTO_REJECT_CALL`             | Auto-reject incoming WhatsApp calls                           | `false`                                      | `WHATSAPP_AUTO_REJECT_CALL=true`              |
| `WHATSAPP_WEBHOOK`                      | Webhook URL(s) for events (comma-separated)                   | -                                            | `WHATSAPP_WEBHOOK=https://webhook.site/xxx`   |
| `WHATSAPP_WEBHOOK_SECRET`               | Webhook HMAC secret; generate one with `openssl rand -hex 32`. Empty or a published value (`secret`, `super-secret-key`, `your-private-key`) is replaced by a random per-process key | -            | `WHATSAPP_WEBHOOK_SECRET=<generated key>`    |
| `WHATSAPP_WEBHOOK_INSECURE_SKIP_VERIFY` | Skip TLS verification for webhooks (insecure)                 | `false`                                      | `WHATSAPP_WEBHOOK_INSECURE_SKIP_VERIFY=true`  |
| `WHATSAPP_WEBHOOK_EVENTS`               | Whitelist of events to forward (comma-separated, empty = all) | -                                            | `WHATSAPP_WEBHOOK_EVENTS=message,message.ack` |
| `WHATSAPP_WEBHOOK_IGNORE_JIDS`          | JIDs/wildcards to skip when forwarding (comma-separated)      | -                                            | `WHATSAPP_WEBHOOK_IGNORE_JIDS=@g.us`          |
| `WHATSAPP_WEBHOOK_ALL_DEVICE_RECEIPTS`  | Forward all linked-device receipts; consumers must handle duplicates and out-of-order updates   | `false`                                      | `WHATSAPP_WEBHOOK_ALL_DEVICE_RECEIPTS=true`   |
| `WHATSAPP_WEBHOOK_DEVICE_MERGE_GLOBAL`  | Per-device webhook adds to the global URLs instead of replacing them | `false`                               | `WHATSAPP_WEBHOOK_DEVICE_MERGE_GLOBAL=true`   |
| `WHATSAPP_ACCOUNT_VALIDATION`           | Enable account validation                                     | `true`                                       | `WHATSAPP_ACCOUNT_VALIDATION=false`           |
| `WHATSAPP_PRESENCE_ON_CONNECT`          | Presence on connect: `available`, `unavailable`, or `none`    | `unavailable`                                | `WHATSAPP_PRESENCE_ON_CONNECT=unavailable`    |
| `WHATSAPP_FULL_HISTORY_SYNC`            | Pair as Desktop and ask the phone for the FULL history (new pairings only) | `false`                                      | `WHATSAPP_FULL_HISTORY_SYNC=true`             |
| `WHATSAPP_FULL_HISTORY_DAYS`            | Days of history requested when full history sync is on        | `3650`                                       | `WHATSAPP_FULL_HISTORY_DAYS=365`              |
| `WHATSAPP_FULL_HISTORY_SIZE_MB`         | Size limit (MB) requested when full history sync is on        | `10240`                                      | `WHATSAPP_FULL_HISTORY_SIZE_MB=2048`          |
| `WHATSAPP_PROXY`                        | Outbound proxy for the WhatsApp WebSocket (SOCKS5/HTTP/HTTPS) | -                                            | `WHATSAPP_PROXY=socks5://user:pass@host:1080` |
| `WHATSAPP_PRESENCE_PULSE_ENABLED`       | Enable daily available/unavailable presence pulse             | `true`                                       | `WHATSAPP_PRESENCE_PULSE_ENABLED=false`       |
| `WHATSAPP_PRESENCE_PULSE_INTERVAL`      | Interval between presence pulses                              | `24h`                                        | `WHATSAPP_PRESENCE_PULSE_INTERVAL=24h`        |
| `WHATSAPP_PRESENCE_PULSE_DURATION`      | Duration to stay available during each pulse                  | `5m`                                         | `WHATSAPP_PRESENCE_PULSE_DURATION=5m`         |
| `CHATWOOT_ENABLED`                      | Enable Chatwoot integration                                   | `false`                                      | `CHATWOOT_ENABLED=true`                       |
| `CHATWOOT_URL`                          | Chatwoot instance URL                                         | -                                            | `CHATWOOT_URL=https://app.chatwoot.com`       |
| `CHATWOOT_API_TOKEN`                    | Chatwoot API access token                                     | -                                            | `CHATWOOT_API_TOKEN=your-api-token`           |
| `CHATWOOT_ACCOUNT_ID`                   | Chatwoot account ID                                           | -                                            | `CHATWOOT_ACCOUNT_ID=12345`                   |
| `CHATWOOT_INBOX_ID`                     | Chatwoot inbox ID                                             | -                                            | `CHATWOOT_INBOX_ID=67890`                     |
| `CHATWOOT_DEVICE_ID`                    | WhatsApp device ID for Chatwoot (single-device/env fallback)  | -                                            | `CHATWOOT_DEVICE_ID=628xxx@s.whatsapp.net`    |
| `CHATWOOT_ALLOWED_HOSTS`                | Allowlist of Chatwoot hosts for per-device configs (SSRF guard) | -                                          | `CHATWOOT_ALLOWED_HOSTS=app.chatwoot.com,chat.example.com` |
| `CHATWOOT_IMPORT_MESSAGES`              | Enable message history sync to Chatwoot                       | `false`                                      | `CHATWOOT_IMPORT_MESSAGES=true`               |
| `CHATWOOT_DAYS_LIMIT_IMPORT_MESSAGES`   | Days of history to import                                     | `3`                                          | `CHATWOOT_DAYS_LIMIT_IMPORT_MESSAGES=7`       |
| `CHATWOOT_IMPORT_DB_URI`                | Direct Chatwoot PostgreSQL URI for history sync               | -                                            | `CHATWOOT_IMPORT_DB_URI=postgresql://user:pass@host:5432/chatwoot_production?sslmode=disable` |
| `CHATWOOT_IMPORT_PLACEHOLDER_MEDIA_MESSAGE` | Insert text placeholders for media rows during direct DB import | `true`                                    | `CHATWOOT_IMPORT_PLACEHOLDER_MEDIA_MESSAGE=true` |
| `CHATWOOT_IMPORT_MEDIA_WITH_REST`       | Upload direct-DB import media rows through Chatwoot REST       | `false`                                      | `CHATWOOT_IMPORT_MEDIA_WITH_REST=true`        |
| `CHATWOOT_AUTO_CREATE`                  | Auto-create or reuse the Chatwoot API inbox at startup        | `false`                                      | `CHATWOOT_AUTO_CREATE=true`                   |
| `CHATWOOT_INBOX_NAME`                   | Inbox name used when auto-create is enabled                   | `WhatsApp`                                   | `CHATWOOT_INBOX_NAME=WhatsApp Support`        |
| `CHATWOOT_WEBHOOK_URL`                  | Public WA GoGate Chatwoot reply webhook URL                        | -                                            | `CHATWOOT_WEBHOOK_URL=https://api.example.com/chatwoot/webhook` |
| `CHATWOOT_WEBHOOK_SECRET`               | Secret for incoming Chatwoot webhooks (verifies Chatwoot's signature). Empty rejects calls | -               | `CHATWOOT_WEBHOOK_SECRET=channel-webhook-secret` |
| `CHATWOOT_WEBHOOK_ALLOW_UNSIGNED`       | Accept Chatwoot webhooks when no secret is configured (insecure) | `false`                                  | `CHATWOOT_WEBHOOK_ALLOW_UNSIGNED=true`        |
| `CHATWOOT_WEBHOOK_SIGNATURE_TOLERANCE`  | Maximum age of a signed Chatwoot webhook's timestamp           | `5m`                                         | `CHATWOOT_WEBHOOK_SIGNATURE_TOLERANCE=2m`     |
| `CHATWOOT_REOPEN_CONVERSATION`          | Reopen resolved Chatwoot conversations for returning contacts  | `true`                                       | `CHATWOOT_REOPEN_CONVERSATION=false`          |
| `CHATWOOT_CONVERSATION_PENDING`         | Create new Chatwoot conversations as pending                  | `false`                                      | `CHATWOOT_CONVERSATION_PENDING=true`          |
| `CHATWOOT_IGNORE_JIDS`                  | JIDs or wildcards to exclude from Chatwoot forwarding          | -                                            | `CHATWOOT_IGNORE_JIDS=@g.us,628123@s.whatsapp.net` |
| `CHATWOOT_SIGN_MSG`                     | Prefix Chatwoot agent replies with the agent name             | `false`                                      | `CHATWOOT_SIGN_MSG=true`                      |
| `CHATWOOT_SIGN_DELIMITER`               | Delimiter between Chatwoot agent signature and message body   | `\n\n`                                       | `CHATWOOT_SIGN_DELIMITER=" - "`               |
| `CHATWOOT_FORWARD_REST_SENDS`           | Mirror immediate REST text and file sends to the sending device’s Chatwoot inbox | `false`                     | `CHATWOOT_FORWARD_REST_SENDS=true`            |
| `CHATWOOT_FORWARD_EDITS`                | Mirror WhatsApp edits into Chatwoot threaded notes            | `true`                                       | `CHATWOOT_FORWARD_EDITS=false`                |
| `CHATWOOT_FORWARD_DELETES`              | Mirror WhatsApp delete-for-everyone events into Chatwoot notes | `true`                                      | `CHATWOOT_FORWARD_DELETES=false`              |
| `CHATWOOT_EVENTS`                       | Events forwarded to Chatwoot (empty = follow `WHATSAPP_WEBHOOK_EVENTS`) | -                                   | `CHATWOOT_EVENTS=message`                     |
| `CHATWOOT_MESSAGE_READ`                 | Sync read state for linked WhatsApp/Chatwoot messages         | `false`                                      | `CHATWOOT_MESSAGE_READ=true`                  |
| `CHATWOOT_MESSAGE_DELETE`               | Delete linked opposite-side messages when deletion is reported | `false`                                     | `CHATWOOT_MESSAGE_DELETE=true`                |
| `CHATWOOT_REVOKE_ON_DELETE`             | Revoke on WhatsApp the messages deleted in Chatwoot only      | `false`                                      | `CHATWOOT_REVOKE_ON_DELETE=true`              |

**Documentation:**

- For detailed webhook payload schemas, security implementation, and integration examples, see
  [Webhook Payload Documentation](./docs/webhook-payload.md).
- For the comprehensive Chatwoot integration guide, see
  [Chatwoot Integration Documentation](./docs/chatwoot.md).
- For OAuth deployment and security details, see [MCP OAuth](./docs/mcp-oauth.md).

Run `./whatsapp --help` to see all command-line flags.

## Requirements

### System Requirements

- **Go 1.26.0 or later** (when building from source)
- **FFmpeg** (for media processing)

### Supported Platforms

- Linux (x86_64, ARM64)
- macOS (Intel, Apple Silicon)
- Windows (x86_64; WSL recommended)

### Dependencies (without Docker)

- macOS:
  - `brew install ffmpeg webp`
  - `export CGO_CFLAGS_ALLOW="-Xpreprocessor"`
- Linux:
  - `sudo apt update`
  - `sudo apt install ffmpeg webp`
- Windows (WSL is recommended; see [Install WSL](https://docs.microsoft.com/en-us/windows/wsl/install)):
  - Install [FFmpeg](https://www.ffmpeg.org/download.html#build-windows).
  - Install [libwebp](https://developers.google.com/speed/webp/download), then extract it and add its `bin` directory
    to `PATH`.

> **Note**: The `webp` package provides `cwebp` (encoder), `dwebp` (decoder), and `webpmux` (frame extractor) tools.
> FFmpeg is required for media processing. The libwebp tools (`webpmux` + `dwebp`) are used for animated WebP sticker support.

## How to use

### Basic

1. Clone the repository: `git clone https://github.com/BupatiTegal/WA-GoGate`.
2. Open the cloned directory in a terminal.
3. Run `cd src`.
4. Run `go run . rest`.
5. Open `http://localhost:3000`.

### Docker

Docker avoids the need to install Go, FFmpeg, and libwebp directly on the host.

1. Clone the repository: `git clone https://github.com/BupatiTegal/WA-GoGate`.
2. Open the cloned directory in a terminal.
3. Copy the environment file: `cp src/.env.example src/.env`.
4. Run `docker compose up -d --build`.
5. Open `http://localhost:3000`.

### Build your own binary

1. Clone the repository: `git clone https://github.com/BupatiTegal/WA-GoGate`.
2. Open the cloned directory in a terminal.
3. Run `cd src`.
4. Build the binary:
   - Linux and macOS: `go build -o wa-gogate`
   - Windows (Command Prompt or PowerShell): `go build -o wa-gogate.exe`
5. Start the server:
   - Linux and macOS: `./wa-gogate rest`
   - Windows: `.\wa-gogate.exe rest`
6. Open `http://localhost:3000` in a browser.

Run `./wa-gogate --help` (or `.\wa-gogate.exe --help` on Windows) to see all flags. Run `./wa-gogate version` to
print only the version number (for example, `9.6.0`).

### Cross-compile for Raspberry Pi (ARM)

To build for a Raspberry Pi or another ARM device without a C toolchain (CGO), use the `purego` build tag. This
selects a pure-Go SQLite implementation.

1. Clone the repository: `git clone https://github.com/BupatiTegal/WA-GoGate`.
2. Open the cloned directory in a terminal.
3. Run `cd src`.
4. **Build for Raspberry Pi Zero / 1 (ARMv6):**

   ```bash
   CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=6 go build -tags purego -o wa-gogate-armv6
   ```

5. **Build for Raspberry Pi 2 / 3 / 4 (ARMv7 32-bit):**

   ```bash
   CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go build -tags purego -o wa-gogate-armv7
   ```

6. Transfer the binary to your Pi, give it execution permission (`chmod +x`), and run it:
   - If you built ARMv6: `./wa-gogate-armv6 rest`
   - If you built ARMv7: `./wa-gogate-armv7 rest`

### MCP Server (Model Context Protocol)

MCP is not a separate mode or process — it's served by the REST server itself. Whenever `./wa-gogate rest` is
running, the MCP endpoint is available at `http://<host>:<port><base-path>/mcp` (default
`http://localhost:3000/mcp`) using the streamable HTTP transport. Disable it with `MCP_ENABLED=false` or
`--mcp-enabled=false` (default: enabled).

#### Available MCP Tools

There are eight consolidated tools; agents choose behavior through a `type`/`action` argument instead of one tool per
operation:

| Tool               | `type` / `action` values                                                                                                                                     |
|--------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------------|
| `whatsapp_send`    | `text`, `image`, `video`, `audio`, `document`, `sticker`, `location`, `contact`, `poll`, `link`, `forward`, `interactive`, `chat_presence`, `presence`        |
| `whatsapp_schedule` | `list`, `get`, `pause`, `resume`, `cancel`                                                                                                                    |
| `whatsapp_message` | `react`, `edit`, `revoke`, `delete`, `mark_read`, `mark_played`, `star`, `unstar`, `pin`, `unpin`, `download_media`                                           |
| `whatsapp_chat`    | `list_chats`, `list_contacts`, `get_messages`, `archive`, `pin`, `read`, `set_disappearing`, `request_history`                                                |
| `whatsapp_group`   | `create`, `join_with_link`, `info_from_link`, `leave`, `info`, `participants`, `add_participants`, `remove_participants`, `promote`, `demote`, `invite_link`, `set_name`, `set_topic`, `set_settings`, `set_photo`, `remove_photo`, `join_requests`, `manage_join_requests` |
| `whatsapp_app`     | `status`, `login_qr`, `login_code`, `logout`, `reconnect`                                                                                                     |
| `whatsapp_newsletter` | `follow`, `unfollow`, `info`, `directory`, `messages`, `message_updates`, `live_updates_subscribe`, `live_updates_unsubscribe`, `live_updates_list`        |
| `whatsapp_user`    | `info`, `check`, `business_profile`, `avatar`, `subscribe_presence`, `set_push_name`, `my_privacy`, `my_groups`, `my_newsletters`, `my_contacts_detailed` |

For `whatsapp_message` actions `pin` and `unpin`, supply the chat’s `phone` and the original
`message_id` stored for the selected device. `pin` accepts an optional `duration` in seconds
(`86400`, `604800`, or `2592000`, default `604800`). A successful response acknowledges the request.

`whatsapp_send` also accepts `scheduled_at`, `timezone`, `recurrence`, `weekdays`, `day_of_month`, `end_at`, and
`occurrence_limit` to schedule the message instead of sending it now (except `interactive`, `chat_presence`, and `presence`); manage the result with `whatsapp_schedule`.

For `whatsapp_message` with `action: "download_media"`, the default `return: "path"` gives the server-local path.
Remote clients can set `return: "content"` to receive media from the specified chat and message on the selected device.
Content mode requires WA GoGate's built-in Basic Auth or MCP OAuth. Both use accounts configured in `APP_BASIC_AUTH`.
The result's `content` array contains a text summary followed by an image, audio, or embedded binary resource block
with its MIME type. Clients must support the corresponding block to use the file. `structuredContent` contains only
metadata. The inline limit is 5 MiB before Base64 encoding. WA GoGate rejects larger files before downloading when
the message reports their size. Otherwise it bounds the transfer and checks the downloaded bytes. The error gives
the media type and size, or a lower bound when the transfer stops early.

#### Uploading a private document

From a connected MCP client, call `whatsapp_send` with a local file's bytes in `content_base64`.
Use the configured Basic Auth credentials or MCP OAuth token for the connection. These example
tool arguments send a text attachment containing `Hello!` and a newline. Replace the example
recipient and device ID with your own.

```json
{
  "type": "document",
  "phone": "12025550123",
  "device_id": "office",
  "filename": "note.txt",
  "mime_type": "text/plain",
  "content_base64": "SGVsbG8hCg=="
}
```

Encode the file on the client with standard Base64. `filename` is an optional display name.
For a document, supply a concrete MIME type such as `application/pdf`. If omitted, WA GoGate
uses the filename extension and then the bytes. Documents accept general file types. Images, video, audio, and stickers use their
respective format checks. To send a public document by URL, pass `file_url` as the sole media
source. The existing URL policy blocks private and loopback addresses by default.

The MCP HTTP endpoint accepts up to 4 MiB (4,194,304 bytes) for the entire JSON request.
Base64 takes four characters per three file bytes, so an inline file must be smaller than
3 MiB, with room left for the tool arguments and JSON envelope. A reverse proxy may impose
a smaller limit. For larger private documents, use a multipart `file` upload to
`POST /send/file`, which accepts documents up to 50,000,000 bytes.

#### Device selection

For multi-device deployments, the `X-Device-Id` header on the MCP client connection selects the device used by
every tool call on that connection. If omitted, it falls back to the default device, just like REST. Any individual
call can override it with an optional `device_id` argument.

### MCP Configuration

Point your MCP client at the `/mcp` endpoint. It inherits the REST server's Basic Auth, so include the same
`Authorization` header your REST calls use:

```json
{
  "mcpServers": {
    "whatsapp": {
      "url": "http://localhost:3000/mcp",
      "headers": {
        "Authorization": "Basic dXNlcjpzZWNyZXQ=",
        "X-Device-Id": "628123456789"
      }
    }
  }
}
```

`headers` is optional: include `Authorization` only when Basic Auth is configured, and `X-Device-Id` only for
multi-device setups.

#### OAuth for remote MCP clients

OAuth 2.1 is available for remote clients that cannot attach a Basic Auth header. It is disabled by default. A minimal
configuration is:

```env
APP_BASIC_AUTH=admin:replace-with-a-strong-password
MCP_ENABLED=true
MCP_OAUTH_ENABLED=true
MCP_OAUTH_ISSUER_URL=https://gowa.example.com
```

When OAuth is enabled, `/mcp` accepts either a Bearer token or the configured Basic Auth credentials. OAuth does not
authenticate REST or UI routes. See [MCP OAuth](./docs/mcp-oauth.md) for client setup, reverse-proxy requirements,
subpath behavior, and the security model.

#### Migrating from the standalone MCP mode

- `./whatsapp mcp` → `./wa-gogate rest` (MCP is now included automatically).
- `http://localhost:8080/sse` → `http://localhost:3000/mcp`.
- 40 granular tools → 5 consolidated tools (agents choose actions through the `type`/`action` field).

### Production REST Server (Docker)

WA GoGate images are published to the GitHub Container Registry:

```bash
docker volume create wagagate-storages
docker volume create wagagate-statics
docker run --detach \
  --publish 3000:3000 \
  --name wa-gogate \
  --restart always \
  --volume wagagate-storages:/app/storages \
  --volume wagagate-statics:/app/statics \
  ghcr.io/bupatitegal/wa-gogate:latest \
  rest --autoreply="Don't reply to this message, please"
```

### Production REST Server (Docker Compose)

Create a `docker-compose.yml` file:

```yml
services:
  wa-gogate:
    image: ghcr.io/bupatitegal/wa-gogate:latest
    container_name: wa-gogate
    restart: always
    ports:
      - "3000:3000"
    volumes:
      - wagagate_storages:/app/storages
      - wagagate_statics:/app/statics
    environment:
      # Set a strong, unique password. Keep real credentials in an
      # untracked .env file or your secret manager — never in git.
      - APP_BASIC_AUTH=yourUsername:yourStrongPassword
      - APP_PORT=3000
      - APP_OS=WA GoGate
      - WHATSAPP_ACCOUNT_VALIDATION=false

volumes:
  wagagate_storages:
  wagagate_statics:
```

Start the stack with `docker compose up -d`.

### Production Server (Binary)

Download a binary from the [releases page](https://github.com/BupatiTegal/WA-GoGate/releases/latest), then
run it with the `rest` subcommand.

You may also fork or modify the source code.

## Current API

### MCP (Model Context Protocol) API

- Served at `/mcp` by the REST server using streamable HTTP whenever `MCP_ENABLED` is true. With `APP_BASE_PATH`
  set, the route is `<base-path>/mcp`.
- Available tools are listed in the "Available MCP Tools" section above.
- Compatible with MCP-enabled AI tools and agents.

### HTTP REST API

- Check [docs/openapi.yaml](./docs/openapi.yaml) for detailed API specifications.
- Use [Swagger Editor](https://editor.swagger.io) to visualize the API.
- See the [official Go, Node, and PHP SDKs](./docs/sdk/readme.md) for installation and release details.
- Generate HTTP clients using [openapi-generator](https://openapi-generator.tech/#try).

| Status   | Operation                              | Method | URL                                 |
|----------|----------------------------------------|--------|-------------------------------------|
| ✅       | Server Metrics                         | GET    | /app/metrics                        |
| ✅       | Subscribe Contact Presence             | POST   | /user/presence/subscribe             |
| Experimental | Send Buttons, Location Request, Carousel | POST | /send/interactive                   |
| ✅       | Health Check                           | GET    | /health                             |
| ✅       | List Devices                           | GET    | /devices                            |
| ✅       | Add Device                             | POST   | /devices                            |
| ✅       | Get Device Info                        | GET    | /devices/:device_id                 |
| ✅       | Remove Device                          | DELETE | /devices/:device_id                 |
| ✅       | Login Device (QR)                      | GET    | /devices/:device_id/login           |
| ✅       | Login Device (Code)                    | POST   | /devices/:device_id/login/code      |
| ✅       | Logout Device                          | POST   | /devices/:device_id/logout          |
| ✅       | Reconnect Device                       | POST   | /devices/:device_id/reconnect       |
| ✅       | Get Device Status                      | GET    | /devices/:device_id/status          |
| ✅       | Get Device Webhook                     | GET    | /devices/:device_id/webhook         |
| ✅       | Set Device Webhook                     | PATCH  | /devices/:device_id/webhook         |
| ✅       | Log In with QR Code                    | GET    | /app/login                          |
| ✅       | Log In with Pairing Code               | GET    | /app/login-with-code                |
| ✅       | Passkey Pairing Status                 | GET    | /app/passkey                        |
| ✅       | Passkey Pairing Response               | POST   | /app/passkey/response               |
| ✅       | Confirm Passkey Pairing                | POST   | /app/passkey/confirm                |
| ✅       | Logout                                 | GET    | /app/logout                         |
| ✅       | Reconnect                              | GET    | /app/reconnect                      |
| ✅       | Devices                                | GET    | /app/devices                        |
| ✅       | Connection Status                      | GET    | /app/status                         |
| ✅       | App Info (version, limits)             | GET    | /app/info                           |
| ✅       | User Info                              | GET    | /user/info                          |
| ✅       | User Avatar                            | GET    | /user/avatar                        |
| ✅       | Change User Avatar                     | POST   | /user/avatar                        |
| ✅       | Change User Push Name                  | POST   | /user/pushname                      |
| ✅       | List My Groups*                        | GET    | /user/my/groups                     |
| ✅       | List My Newsletters                    | GET    | /user/my/newsletters                |
| ✅       | Get My Privacy Settings                | GET    | /user/my/privacy                    |
| ✅       | List My Contacts                       | GET    | /user/my/contacts                   |
| ✅       | List My Contacts (detailed names)      | GET    | /user/my/contacts/detailed          |
| ✅       | Check WhatsApp User                    | GET    | /user/check                         |
| ✅       | Get Business Profile                   | GET    | /user/business-profile              |
| ✅       | Send Message                           | POST   | /send/message                       |
| ✅       | Send Image                             | POST   | /send/image                         |
| ✅       | Send Audio                             | POST   | /send/audio                         |
| ✅       | Send File                              | POST   | /send/file                          |
| ✅       | Send Video                             | POST   | /send/video                         |
| ✅       | Send Sticker                           | POST   | /send/sticker                       |
| ✅       | Send Contact                           | POST   | /send/contact                       |
| ✅       | Send Link                              | POST   | /send/link                          |
| ✅       | Send Location                          | POST   | /send/location                      |
| ✅       | Send Poll / Vote                       | POST   | /send/poll                          |
| ✅       | Send Presence                          | POST   | /send/presence                      |
| ✅       | Send Chat Presence (Typing Indicator)  | POST   | /send/chat-presence                 |
| ✅       | List Scheduled Sends                   | GET    | /send/schedules                     |
| ✅       | Get Scheduled Send                     | GET    | /send/schedules/:schedule_id        |
| ✅       | Pause Scheduled Send                   | POST   | /send/schedules/:schedule_id/pause  |
| ✅       | Resume Scheduled Send                  | POST   | /send/schedules/:schedule_id/resume |
| ✅       | Cancel Scheduled Send                  | POST   | /send/schedules/:schedule_id/cancel |
| ✅       | Revoke Message                         | POST   | /message/:message_id/revoke         |
| ✅       | React Message                          | POST   | /message/:message_id/reaction       |
| ✅       | Delete Message                         | POST   | /message/:message_id/delete         |
| ✅       | Edit Message                           | POST   | /message/:message_id/update         |
| ✅       | Mark Message as Read                   | POST   | /message/:message_id/read           |
| ✅       | Mark Audio Message as Played           | POST   | /message/:message_id/played         |
| ✅       | Star Message                           | POST   | /message/:message_id/star           |
| ✅       | Unstar Message                         | POST   | /message/:message_id/unstar         |
| ✅       | Pin Message                            | POST   | /message/:message_id/pin            |
| ✅       | Unpin Message                          | POST   | /message/:message_id/unpin          |
| ✅       | Forward Message                        | POST   | /message/:message_id/forward        |
| ✅       | Download Message Media                 | GET    | /message/:message_id/download       |
| ✅       | Reject Call                            | POST   | /call/reject                        |
| ✅       | Get Call Logs                          | GET    | /call/logs                          |
| ✅       | Join Group with Link                   | POST   | /group/join-with-link               |
| ✅       | Get Group Info from Link               | GET    | /group/info-from-link               |
| ✅       | Get Group Info                         | GET    | /group/info                         |
| ✅       | Leave Group                            | POST   | /group/leave                        |
| ✅       | Create Group                           | POST   | /group                              |
| ✅       | List Group Participants                | GET    | /group/participants                 |
| ✅       | Add Group Participants                 | POST   | /group/participants                 |
| ✅       | Remove Group Participants              | POST   | /group/participants/remove          |
| ✅       | Promote Group Participants             | POST   | /group/participants/promote         |
| ✅       | Demote Group Participants              | POST   | /group/participants/demote          |
| ✅       | Export Group Participants (CSV)        | GET    | /group/participants/export          |
| ✅       | List Group Join Requests               | GET    | /group/participant-requests         |
| ✅       | Approve Group Join Requests            | POST   | /group/participant-requests/approve |
| ✅       | Reject Group Join Requests             | POST   | /group/participant-requests/reject  |
| ✅       | Set Group Photo                        | POST   | /group/photo                        |
| ✅       | Set Group Name                         | POST   | /group/name                         |
| ✅       | Lock or Unlock Group Settings          | POST   | /group/locked                       |
| ✅       | Set Group Announcement Mode            | POST   | /group/announce                     |
| ✅       | Set Group Topic                        | POST   | /group/topic                        |
| ✅       | Get Group Invite Link                  | GET    | /group/invite-link                  |
| ✅       | Follow Newsletter                      | POST   | /newsletter/follow                  |
| ✅       | Unfollow Newsletter                    | POST   | /newsletter/unfollow                |
| ✅       | Get Newsletter Info (JID or invite)    | GET    | /newsletter/info                    |
| ✅       | Search Newsletter Directory            | GET    | /newsletter/directory               |
| ✅       | Get Newsletter Messages                | GET    | /newsletter/messages                |
| ✅       | Get Newsletter Message Updates         | GET    | /newsletter/message-updates         |
| ✅       | List Newsletter Live Updates           | GET    | /newsletter/live-updates            |
| ✅       | Subscribe Newsletter Live Updates      | POST   | /newsletter/live-updates            |
| ✅       | Unsubscribe Newsletter Live Updates    | DELETE | /newsletter/live-updates            |
| ✅       | Download Newsletter Message Media      | GET    | /newsletter/messages/{server_id}/download |
| ✅       | Get Chat List                          | GET    | /chats                              |
| ✅       | Get Chat Messages                      | GET    | /chat/:chat_jid/messages            |
| ✅       | Pin Chat                               | POST   | /chat/:chat_jid/pin                 |
| ✅       | Archive Chat                           | POST   | /chat/:chat_jid/archive             |
| ✅       | Mark Chat as Read or Unread            | POST   | /chat/:chat_jid/read                |
| ✅       | Set Disappearing Messages              | POST   | /chat/:chat_jid/disappearing        |
| ✅       | Request Chat History (Load Older Msgs) | POST   | /chat/:chat_jid/history             |
| ✅       | Chatwoot Sync History                  | POST   | /chatwoot/sync                      |
| ✅       | Chatwoot Sync Status                   | GET    | /chatwoot/sync/status               |
| ✅       | List Chatwoot Configurations           | GET    | /chatwoot/configs                   |
| ✅       | Get Device Chatwoot Configuration      | GET    | /devices/:device_id/chatwoot/config |
| ✅       | Set Device Chatwoot Configuration      | PUT    | /devices/:device_id/chatwoot/config |
| ✅       | Delete Device Chatwoot Configuration   | DELETE | /devices/:device_id/chatwoot/config |
| ✅       | Chatwoot Reply Webhook                 | POST   | /chatwoot/webhook                   |
| ✅       | Device Chatwoot Reply Webhook          | POST   | /chatwoot/webhook/:device_id        |

`✅` = available. `*` = has known limitations; see the notes below.

**Notes:**

- `*List My Groups`: Returns a maximum of 500 groups because of a WhatsApp protocol limitation. WhatsApp's servers,
  not this API, enforce the limit. See the [whatsmeow source](https://github.com/tulir/whatsmeow/blob/main/group.go)
  for details.
- `/health` is public and always registered at the root path, even when `APP_BASE_PATH` is set.
- Chatwoot routes are registered only when `CHATWOOT_ENABLED=true`.

## User Interface

### MCP UI

- Set up MCP (tested in Cursor)
  ![Setup MCP](https://i.ibb.co/vCg4zNWt/mcpsetup.png)
- Test MCP
  ![Test MCP](https://i.ibb.co/B2LX38DW/mcptest.png)
- Successful MCP setup
  ![Success MCP](https://i.ibb.co/1fCx0Myc/mcpsuccess.png)

### Web dashboard

The dashboard is a single self-contained HTML file published by the
[aldinokemal/gowa-ui](https://github.com/aldinokemal/gowa-ui) project. Each release publishes a
`gowa-ui.html`; the server downloads the latest release at
startup (and every `APP_UI_UPDATE_INTERVAL`, which defaults to 3h), verifies its SHA-256 digest, caches it under
`storages/ui/`, and serves it at `/` behind Basic Auth.

| Setting                  | Default              | Purpose                                                             |
|--------------------------|----------------------|---------------------------------------------------------------------|
| `APP_UI_ENABLED`         | `true`               | Serve the dashboard at `/`; `false` returns a JSON banner (API-only) |
| `APP_UI_AUTO_UPDATE`     | `true`               | Download/refresh from GitHub; disable for air-gapped deployments     |
| `APP_UI_REPO`            | `aldinokemal/gowa-ui` | Repository the updater follows—always its latest release, not a version pin |
| `APP_UI_ASSET_NAME`      | `gowa-ui.html`       | Release asset filename to download                                   |
| `APP_UI_UPDATE_INTERVAL` | `3h`                 | How often to check `releases/latest`                                 |
| `APP_UI_GITHUB_TOKEN`    | (empty)              | Optional token to raise the GitHub API rate limit                    |
| `APP_UI_ASSET_SHA256`    | (empty)              | Supply-chain pin: refuse any dashboard whose SHA-256 differs         |

Trust model: the release digest proves the download matches what GitHub advertises, not who published it.
Operators who audit a specific build can pin it with `APP_UI_ASSET_SHA256` (each release ships a `.sha256`
asset—this is the only setting that pins an exact build), point `APP_UI_REPO` at a fork they control
(the updater still tracks that repo's latest release), or pre-seed the cache and disable auto-update entirely.

Air-gapped servers: place a downloaded `gowa-ui.html` at `storages/ui/index.html` and set
`APP_UI_AUTO_UPDATE=false`. The dashboard can also be self-hosted anywhere static and pointed at this
server's URL (see the gowa-ui README).

### macOS Note

If you see `invalid flag in pkg-config --cflags: -Xpreprocessor`, run:

```bash
export CGO_CFLAGS_ALLOW="-Xpreprocessor"
```

## Important

- This project is unofficial and not affiliated with WhatsApp.
- Use the official WhatsApp Business Platform when you require a supported, production-grade integration.
- Never commit credentials, `.env` files, session databases, or cookies to version control.
  WA GoGate's `.gitignore` excludes them; keep real secrets in untracked local files or a
  secret manager.
- This project follows the [Code of Conduct](./CODE_OF_CONDUCT.md).

## License

WA GoGate is released under the [MIT License](./LICENCE.txt).
