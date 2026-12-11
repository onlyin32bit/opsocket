# Changelog

## v0.3.0

- Declare an event's TypeScript contract from the type that owns its name. `TypeScriptSchema.EventTypes` reads `Name()` and the concrete return type of `Json()`, so the name and payload aren't repeated in `TypeScriptSchema.Events`.

## v0.2.0

- Start a standalone WebSocket server with `New`, `Register`, and `Listen`. `DefaultConfig` mounts `/ws` and requires authentication unless anonymous connections are explicitly enabled.
- Publish events from a handler with `Ctx.Event(...).ToSelf().ToRoom(...).Publish()`. Targets combine without duplicate delivery, and `TypedEvent` adapts events with concrete JSON payload types.
- Add package documentation for pkg.go.dev and describe in the README when opsocket fits.
- Add a documentation site with guides, a roadmap, canonical URLs, `robots.txt`, `sitemap.xml`, and an `llms.txt` index.

## v0.1.0

- Provide named WebSocket requests and replies, events, in-process rooms, and heartbeats through a Fiber v2 adapter.
- Reject unauthenticated upgrades on restricted endpoints. Session revocation closes live connections, and reply encoding failures return a structured `INTERNAL` error.
- Generate TypeScript request, response, and event types from Go. Collections can be nullable, byte slices use base64, and unsupported JSON types cause generation to fail.
- Add runnable examples for a hello operation, public chat rooms, and an authenticated scoreboard.
- Document wire protocol v1, reconnect behavior, and generator limits. License the module under Apache-2.0.
- Run Go race tests, strict TypeScript compilation, and live Chromium tests locally and in GitHub Actions.
