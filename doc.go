// Package opsocket provides typed WebSocket RPC and live events for Go services.
// A client can call a named Go operation and receive server-pushed updates over
// the same connection.
//
// Start a standalone server with [New], [Socket.Register], and [Socket.Listen],
// or mount a socket on an existing Fiber v2 application with
// [Socket.AttachToFiberWithOptions]. Controller methods receive a [Ctx], which
// exposes the caller's identity and methods for publishing events and managing
// room membership.
//
// [Socket.WriteTypeScript] generates request, reply, and event types from the
// controller registry and declared event payloads. It does not generate a browser
// client. Clients use standard WebSockets with the opsocket JSON wire protocol.
// Room membership and send queues live in one process. Reconnecting clients
// rejoin rooms and fetch fresh state rather than replaying missed events.
package opsocket
