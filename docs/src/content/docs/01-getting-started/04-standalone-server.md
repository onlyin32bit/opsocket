---
title: Run a Standalone Server
description: Start an opsocket server on localhost, register Get and Set operations, and publish an event when a value changes.
order: 4
---

Use `Listen` when opsocket should own the HTTP server. If your application already has a Fiber v2 router, [attach to Fiber instead](/docs/getting-started/attach-to-fiber/).

## Use a local opsocket checkout

This example requires Go 1.25+ and an opsocket checkout that includes `New`, `DefaultConfig`, `Register`, `Listen`, and fluent event publishing. The `v0.1.0` tag does not have those APIs. In a new directory outside the checkout, point your example module at the local directory containing opsocket's `go.mod`:

```bash
mkdir basic-demo
cd basic-demo
go mod init example.com/basic-demo
go mod edit -replace=github.com/onlyin32bit/opsocket=/absolute/path/to/opsocket
```

The replacement applies to this module only. It makes Go use the checkout instead of downloading opsocket from a tag.

## Register `Basic.Get` and `Basic.Set`

Save this as `main.go`. Both operations use the same controller instance, so the mutex protects its value across connections. The value starts at `0` and resets when the process restarts.

```go title="main.go"
package main

import (
	"log"
	"sync"

	"github.com/onlyin32bit/opsocket"
)

type value struct {
	Value int `json:"value"`
}

type basic struct {
	mu    sync.Mutex
	value value
}

func (b *basic) Get(_ *opsocket.Ctx, _ struct{}) (value, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.value, nil
}

func (b *basic) Set(ctx *opsocket.Ctx, next value) (value, error) {
	b.mu.Lock()
	b.value = next
	b.mu.Unlock()

	if err := ctx.Event(opsocket.NewEvent("basic.changed", next)).ToAll().Publish(); err != nil {
		return value{}, err
	}
	return next, nil
}

func main() {
	cfg := opsocket.DefaultConfig()
	cfg.AllowAnonymous = true // Local demo only.
	socket := opsocket.New(cfg)
	if err := socket.Register("Basic", &basic{}); err != nil {
		log.Fatal(err)
	}
	if err := socket.Listen("127.0.0.1:8080"); err != nil {
		log.Fatal(err)
	}
}
```

```bash
go mod tidy
go run .
```

`DefaultConfig()` serves `/ws` and disables anonymous upgrades by default. This demo opts in to anonymous access and binds to loopback. To restrict access, set `Config.Authenticate` and leave `AllowAnonymous` false. `Listen` blocks while serving and returns configuration or listen errors.

## Send a request and read the frames

Open `http://127.0.0.1:8080/` in a browser. The root returns 404 because the server only mounts `/ws`; use that tab's developer console to open a same-origin connection:

```js
const ws = new WebSocket('ws://127.0.0.1:8080/ws');
ws.addEventListener('message', ({ data }) => console.log(JSON.parse(data)));
```

After the greeting (`o: 0`), send `Basic.Set`:

```js
ws.send(JSON.stringify({
  o: 3,
  d: { requestId: '1', requestType: 'Basic.Set', requestData: { value: 7 } }
}));
```

`ToAll()` queues the event (`o: 2`) for every connected client on this socket, including the caller:

```json
{"o":2,"d":{"eventType":"basic.changed","eventData":{"value":7}}}
```

Only the caller gets the reply (`o: 4`), with the same `requestId` it sent:

```json
{"o":4,"d":{"requestId":"1","requestType":"Basic.Set","requestStatus":{"ok":true},"responseData":{"value":7}}}
```

To read the current value, send `Basic.Get` with a new ID and no `requestData`. It replies with `responseData: {"value":7}` if no other client has changed the value, and it sends no event.

```js
ws.send(JSON.stringify({ o: 3, d: { requestId: '2', requestType: 'Basic.Get' } }));
```

`Publish` queues a live event; it does not confirm delivery. `Set` updates the value before publishing, so a publication error does not roll it back. If several clients update the value concurrently, their events are not guaranteed to arrive in write order.

For another runnable standalone server, see [Hello in the examples](/docs/getting-started/examples/). The standalone startup implementation is in [`server.go`](https://github.com/onlyin32bit/opsocket/blob/main/server.go).
