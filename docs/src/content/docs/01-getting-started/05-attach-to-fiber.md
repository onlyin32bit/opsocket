---
title: Attach to Fiber v2
description: Mount an opsocket WebSocket endpoint on a Fiber v2 app alongside ordinary HTTP routes.
order: 5
---

If your app already uses Fiber v2, mount the WebSocket route on its router and keep using `app.Listen`. The adapter takes a `fiber.Router` from `github.com/gofiber/fiber/v2`, so you can also mount it on a group. Do not call `socket.Listen`: that starts a separate HTTP server.

## Mount `/ws` alongside an HTTP route

This example uses `NewSocket` and `RegisterRequestController`, which work both in the current checkout and in `v0.1.0`. To try it outside an existing app, initialize a module and install the tagged dependency:

```bash
go mod init example.com/fiber-demo
go get github.com/onlyin32bit/opsocket@v0.1.0
```

Or use the [local module replacement](/docs/getting-started/standalone-server/#use-a-local-opsocket-checkout) to run it against your checkout.

```go title="main.go"
package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/onlyin32bit/opsocket"
)

type pingReply struct {
	Message string `json:"message"`
}

type health struct{}

func (*health) Ping(_ *opsocket.Ctx, _ struct{}) (pingReply, error) {
	return pingReply{Message: "pong"}, nil
}

func main() {
	app := fiber.New()
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("HTTP route is up")
	})

	socket := opsocket.NewSocket()
	if err := socket.RegisterRequestController("Health", &health{}); err != nil {
		log.Fatal(err)
	}
	socket.AttachToFiber(app, "/ws")

	if err := app.Listen("127.0.0.1:8080"); err != nil {
		log.Fatal(err)
	}
}
```

After saving `main.go`, run `go mod tidy` and `go run .`. Visit `http://127.0.0.1:8080/` to see `HTTP route is up`. From that page, open a WebSocket to `ws://127.0.0.1:8080/ws`. After the greeting, send:

```json
{"o":3,"d":{"requestId":"1","requestType":"Health.Ping"}}
```

The reply has `requestId: "1"`, `requestStatus: {"ok":true}`, and `responseData: {"message":"pong"}`. See the [browser client guide](/docs/guides/browser-client/) for a JavaScript client.

## Choose who can connect

- **Public endpoint:** `AttachToFiber(app, "/ws")` explicitly permits anonymous connections and uses the default same-origin check when an `Origin` header is present. The origin check is not authentication.
- **Authenticated endpoint:** Replace the shortcut with `AttachToFiberWithOptions(app, "/ws", opsocket.AttachOptions{Authenticate: authenticate})`, where `authenticate` verifies your session during the upgrade and returns an `opsocket.Principal` with a non-empty `Subject`. Leave `AllowAnonymous` false to reject upgrades without an authenticated principal. Use operation-level authorization to control what each principal can do.

See [Protect an endpoint](/docs/guides/protect-an-endpoint/) for the authenticated setup. In the [runnable examples](/docs/getting-started/examples/), Rooms uses the public shortcut and Scoreboard uses the authenticated adapter on an app with normal HTTP routes.
