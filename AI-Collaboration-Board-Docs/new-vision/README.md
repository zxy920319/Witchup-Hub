# witchup

## Witchup Hub · 顶层设计评审稿 0.3

[愿景](VISION.md) · [架构与现状](ARCHITECTURE.md) · [数据模型](DATA-MODEL.md) · [统一协议](PROTOCOL.md) · [实时消息](MESSENGER.md) · [家庭记忆](MEMORY.md) · [AI 接口](AI-GATEWAY.md) · [安全](SECURITY.md) · [开发顺序](ROADMAP.md)

产品名采用 Witchup Hub、Home、Vault、Assistant、Memory、Messenger。当前按单 Owner、多设备规划。新接口和里程碑为设计提案。已实现范围请核对 [Go Core 记录](api/README.md)、当前代码和对应验收，下面保留原桌面版说明。

<img src="apps/web/src/assets/witchup.svg" alt="witchup" width="96" height="96">

A human-guided workspace for coordinating multiple external AI sessions: shared instructions, specifications, task ownership, decisions, evidence and retrospectives. The platform records collaboration and supports explicit user-triggered native Codex operations; it does not autonomously schedule agents.

**Status: working local development app.** Projects, classification trees, nested cards, SQLite persistence, owner pairing, durable private drafts, task preparation, published Specs/Instructions, authenticated sessions, authoritative context snapshots, versioned tool requirements, atomic execution ownership, accepted results, explicit parent closure independent review/delivery provenance, source-linked retrospectives, owner-reviewed candidates and confirmed improvement tickets are implemented. Embedded Codex conversation/provider events and production packaging remain in development. See the [current development snapshot](docs/2026-12-03-development-snapshot.md) and [initial evidence record](docs/2026-12-01-dev21-dev23-evidence.md).

**Product direction, 2026-12-01:** double-click local installation and embedded Codex conversation. The installer and protocol experiments have actual evidence; the independent clean Windows machine test was skipped at the user's request and remains unverified.

## Start locally

Requires Windows, Node.js 24 or 26, npm, installed Microsoft Edge or Google Chrome, and Python 3 for documentation checks.

```sh
npm ci --ignore-scripts
npm run dev
```

The native launcher builds the app, starts a private SQLite service on a random loopback port, pairs its private browser context and opens Projects. It keeps drafts in the owner's application data directory. No database or Docker installation is required. Closing the workbench stops its service; an unexpected service exit closes the browser context.

To inspect the preserved visual prototype separately:

```sh
npm run dev:reference -w @witchup/web
```

The prototype remains an independent in-memory design reference. `npm run dev:api` is a private-stdin bootstrap service entry, intended for the launcher rather than a standalone authenticated browser session. Historical PostgreSQL Compose files are retained as infrastructure history; they are not prerequisites for this app.

## Go Core development preview

Run the headless health skeleton with Go 1.26.8.

```sh
go run ./cmd/core
go test ./...
```

The service defaults to `127.0.0.1:8080`. Set `WITCHUP_CORE_ADDR` to a loopback IP and port to override it. Port `0` selects a free port, which is printed on startup. The endpoints are `/api/v1/health/live` and `/api/v1/health/ready`. Readiness probes a process-local memory fixture. The preview has no database connection or launcher dependency.

## Documentation and design

- [witchup brand assets and compatibility](docs/branding.md)

- [Documentation map and source precedence](docs/README.md)
- [Product boundaries](PRODUCT.md) and [visual design system](DESIGN.md)
- [Current MVP source](AI-Collaboration-Board-Docs/docs/15-collaboration-mvp.md)
- [Full specification reading copy](AI-Collaboration-Board-Docs/FULL-SPEC.md)
- [ADR decisions](AI-Collaboration-Board-Docs/docs/adr/) and [32 development tickets](AI-Collaboration-Board-Docs/docs/tickets/)
- [High-fidelity prototype guide](prototypes/collaboration-hifi/README.md), [screens](prototypes/collaboration-hifi/SCREENS.md), [interactions](prototypes/collaboration-hifi/INTERACTIONS.md)
- [Foundation scope and verification](docs/foundation-status.md)

The 0.14 specification reconciles the earlier tickets and API with the local application decisions. Development follows the machine-readable ticket dependencies and evidence gates; existing infrastructure and the prototype are not treated as completed product features. Earlier four-column, hosted-registration and competing knowledge-authority descriptions are superseded history.

## Layout and checks

```text
apps/api/                      TypeScript Fastify local API, SQLite and owner authorization
apps/web/                      Production Projects, nested boards and durable draft UI
apps/desktop/                  Private native launcher and browser lifecycle
packages/contracts/            Infrastructure types; future generated business contracts
AI-Collaboration-Board-Docs/   PRD, specifications, ADRs, draft tickets, contracts and tooling
docs/                          Current design decisions and foundation records
prototypes/                    Preserved high-fidelity visual reference
experiments/                   Earlier low-fidelity and local hook experiments
```

```sh
npm run check
npm run docs:build
npm run docs:check
```

`check` runs type checking, HTTP/configuration tests, builds and documentation validation. CI is configured to repeat these Windows-native checks on Node24 and26; remote CI execution is not claimed by local test results. The production UI currently uses native HTML/CSS/JavaScript modules and the approved visual assets; the design prototype is preserved separately. The React baseline remains a future implementation decision, not a claim that React is already present.

MIT licensed. Third-party fonts, icons and photographs retain their own licenses; see [attribution](THIRD_PARTY_NOTICES.md). Contributions: [CONTRIBUTING.md](CONTRIBUTING.md).


### Local AI headless access

Authorize the local AI for a project in Witchup, then run `witchup --profile local-ai login` once and enter the **AI tool credential** in the hidden prompt. The Windows CLI encrypts the authorization using DPAPI. Reuse `witchup --profile local-ai status` and other commands across conversations and process restarts; no session registration or manual pairing is needed. Witchup must be running to serve its local API; no browser interaction is needed for subsequent CLI calls.

The CLI automatically uses native session IDs from `CODEX_THREAD_ID`, `CLAUDE_CODE_SESSION_ID`, `GEMINI_SESSION_ID` or `DSH_SESSION_ID`, or `WITCHUP_SESSION_ID` supplied by an adapter. Without one it uses a stable profile default binding. `WITCHUP_PROJECT` selects a project when the authorization has multiple grants. Native IDs keep audit and pending command state separate; unavailable native IDs share the default binding. New AI authorizations remain valid until revoked; existing authorizations retain their original expiry. Existing session-only profiles remain supported; reconfigure them once with an AI tool credential to enable automatic binding across conversations.
