# Changelog

## Unreleased

- Provide named WebSocket requests and replies, events, in-process rooms, and heartbeats through a Fiber v2 adapter.
- Start a standalone WebSocket server with `New`, `Register`, and `Listen`. `DefaultConfig` mounts `/ws` and requires authentication unless anonymous connections are explicitly enabled.
- Publish events from a handler with `Ctx.Event(...).ToSelf().ToRoom(...).Publish()`. Targets combine without duplicate delivery, and `TypedEvent` adapts events with concrete JSON payload types.
- Reject unauthenticated upgrades on restricted endpoints. Session revocation closes live connections, and reply encoding failures return a structured `INTERNAL` error.
- Generate TypeScript request, response, and event types from Go. Collections can be nullable, byte slices use base64, and unsupported JSON types cause generation to fail.
- Add runnable examples for a hello operation, public chat rooms, and an authenticated scoreboard.
- Document wire protocol v1, reconnect behavior, and generator limits. License the module under Apache-2.0.
- Run Go race tests, strict TypeScript compilation, and live Chromium tests locally and in GitHub Actions.
