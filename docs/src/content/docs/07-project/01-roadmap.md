---
title: Roadmap
description: Plans for v0.2, the next server and TypeScript improvements, and ideas opsocket is exploring.
order: 1
---

This is the current plan, not a release calendar. See the [changelog](https://github.com/onlyin32bit/opsocket/blob/main/CHANGELOG.md) for release notes and the [getting-started guides](/docs/getting-started/introduction/) for what you can use today.

## Next release

The target for **v0.2** is to release the standalone `New → Register → Listen` workflow and fluent event publishing. Both are available in the current checkout and are newer than the `v0.1.0` tag.

- Ship [`New`, `Register`, and `Listen`](/docs/getting-started/standalone-server/) as the short path for a standalone server. Keep the existing [Fiber attachment path](/docs/getting-started/attach-to-fiber/) for apps that already own their server.
- Ship [fluent event publishing](/docs/guides/publish-events/) with typed or map payloads and explicit recipients. Keep the existing emitters and wire format compatible.
- Verify that the quick start, runnable examples, and TypeScript generation work against the release tag without a local module replacement.

## After that

Graceful shutdown and the optional TypeScript client are the first priorities after v0.2. The other items are planned follow-ups, without release dates.

- **Graceful standalone shutdown.** Stop accepting new connections, give queued writes a bounded chance to finish, and close live sockets. Document what happens when the deadline expires. Shutdown would not acknowledge delivery.
- **Optional TypeScript client.** Add a small `call()` and `on()` API that uses the generated contracts. Handle request IDs, timeouts, and pending calls on close. Raw WebSockets and generated types would still work on their own.
- **Reconnect support.** Add backoff and a hook to resubscribe and fetch a snapshot. The application decides how to restore its state. The client would not retry mutations automatically or replay missed messages.
- **Declare typed events once.** Let a named event definition supply both the Go payload type and its TypeScript contract entry. Keep `NewEvent` with a map for one-off events.
- **Go testing helper.** Make it easier to test operation replies, event order, and which clients receive each event without rebuilding the same WebSocket test setup in every app.
- **Operational visibility.** Provide signals for failed upgrades, slow operations, and queue overflow disconnects without requiring a specific metrics stack.

## Exploring

These ideas need a clearer use case or a design that preserves existing behavior before they become release commitments.

- **Individual operation registration.** Allow developers to register one function or method at a time, alongside controller registration. Both would use the same registry for dispatch and generation.
- **A `net/http` adapter.** Look at mounting opsocket on standard Go HTTP servers when there is demand for using it without Fiber. Start with one additional adapter, not an adapter framework.
- **A machine-readable contract.** Export operation names, request and reply shapes, and event names for tools beyond TypeScript, such as a contract diff in CI.
- **Cancellation for long-running calls.** Explore whether a client should be able to ask the server to stop a specific call. A browser timeout currently stops waiting for a reply; it does not cancel the Go handler.
- **Opt-in idempotency for mutations.** Explore an application-supplied key for safely retrying writes after a lost reply. Keep it separate from `requestId`, which only matches a reply to its call.
- **Cross-instance fan-out.** Explore a broker hook when an app needs to send room events across several Go processes. This would be separate from durable delivery or replay.

Durable replay and automatic mutation retries are not near-term priorities. Today, reconnecting clients should [resubscribe and fetch current state](/docs/guides/reconnect-and-resync/).
