---
title: Quick Start
description: Install opsocket, run the hello example in two browser tabs, and generate your first TypeScript contract.
order: 2
---

## Requirements

- **Go 1.25+**. The standalone example does not need to import Fiber.

This page runs the Hello example from the current checkout. Its standalone startup and fluent event APIs are newer than the `v0.1.0` tag. If you want to use this code in a separate Go module, [point that module at your checkout](/docs/getting-started/standalone-server/#use-a-local-opsocket-checkout).

## 1. Register a controller and start the server

Every exported method on a controller struct pointer becomes a WebSocket operation named `Namespace.Method`. Here is the complete `examples/hello/main.go` server:

```go title="examples/hello/main.go"
package main

import (
	"flag"
	"log"
	"os"

	"github.com/onlyin32bit/opsocket"
)

type sayRequest struct {
	Name string `json:"name"`
}

type greeting struct {
	Message string `json:"message"`
}

type hello struct{}

func (*hello) Say(ctx *opsocket.Ctx, req sayRequest) (greeting, error) {
	if req.Name == "" {
		return greeting{}, opsocket.NewError("NAME_REQUIRED", "name is required")
	}
	g := greeting{Message: "Hello, " + req.Name + "!"}
	if err := ctx.Event(opsocket.NewEvent("hello.greeted", g)).ToAll().Publish(); err != nil {
		return greeting{}, err
	}
	return g, nil
}

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "HTTP listen address")
	generate := flag.Bool("generate", false, "write the TypeScript contract to stdout and exit")
	flag.Parse()

	cfg := opsocket.DefaultConfig()
	cfg.AllowAnonymous = true
	socket := opsocket.New(cfg)
	if err := socket.Register("Hello", &hello{}); err != nil {
		log.Fatal(err)
	}
	if *generate {
		if err := socket.WriteTypeScript(os.Stdout, opsocket.TypeScriptSchema{
			Events: map[string]any{"hello.greeted": greeting{}},
		}); err != nil {
			log.Fatal(err)
		}
		return
	}

	if err := socket.Listen(*addr); err != nil {
		log.Fatal(err)
	}
}
```

## 2. Run and test from two browser tabs

Start the server from the repository root:

```bash title="Start hello example"
go run ./examples/hello
```

Open `http://127.0.0.1:8080` in **two** browser tabs so the WebSocket opens from the same origin. The example serves only `/ws`, so the root page returns 404. Paste this into both developer consoles:

```js title="Browser console (both tabs)"
const socket = new WebSocket('ws://127.0.0.1:8080/ws');
socket.addEventListener('message', ({ data }) => console.log(JSON.parse(data)));
```

Each tab immediately receives a greeting frame (`o: 0`) with its assigned `client_id` and `server_time`. Now send a `Hello.Say` request from one tab:

```js title="Browser console (one tab)"
socket.send(JSON.stringify({
	o: 3,
	d: {
		requestId: '1',
		requestType: 'Hello.Say',
		requestData: { name: 'Ada' }
	}
}));
```

What happens on the wire:

1. **Both tabs** receive the `hello.greeted` event (`o: 2`) containing `{"message": "Hello, Ada!"}`.
2. **Only the calling tab** receives the correlated response (`o: 4`) with `requestId: "1"`, `requestStatus: { ok: true }`, and `responseData: { message: "Hello, Ada!" }`.

> [!TIP]
> This example explicitly allows anonymous connections. For a restricted standalone server, set `Config.Authenticate` and leave `AllowAnonymous` false. If your app already runs Fiber, see [Authentication & Sessions](/docs/core-concepts/authentication-and-sessions/) for `AttachToFiberWithOptions`.

## 3. Generate the TypeScript contract

Pass `-generate` to run the same controller registration and emit `opsocket.gen.ts` without starting Fiber:

```bash title="Generate TypeScript types"
go run ./examples/hello -generate > opsocket.gen.ts
```

Import the generated maps in your frontend codebase:

```ts title="client.ts"
import type { OpsocketEvents, OpsocketOperations } from './opsocket.gen';

type SayRequest = OpsocketOperations['Hello.Say']['request'];
type SayResponse = OpsocketOperations['Hello.Say']['response'];
type Greeted = OpsocketEvents['hello.greeted'];
```

Next, [build a browser client](/docs/guides/browser-client/) that matches replies to calls, [use the generated types](/docs/typescript/use-generated-types/), or try the [Rooms and Scoreboard examples](/docs/getting-started/examples/).
