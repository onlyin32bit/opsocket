package main

import (
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"sync"

	"github.com/gofiber/fiber/v2"
	"github.com/onlyin32bit/opsocket"
)

type roomRequest struct {
	Room string `json:"room"`
}

type addRequest struct {
	Room   string `json:"room"`
	Amount int    `json:"amount"`
}

type score struct {
	Room  string `json:"room"`
	Total int    `json:"total"`
}

type binaryPayload struct {
	Data []byte `json:"data"`
}

type board struct {
	socket *opsocket.Socket
	mu     sync.Mutex
	scores map[string]int
}

func (b *board) Join(ctx *opsocket.Ctx, r roomRequest) (score, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	ctx.Join(r.Room)
	return score{r.Room, b.scores[r.Room]}, nil
}

func (b *board) Leave(ctx *opsocket.Ctx, r roomRequest) error {
	ctx.Leave(r.Room)
	return nil
}

func (b *board) Add(ctx *opsocket.Ctx, r addRequest) (score, error) {
	if err := ctx.RequireRole("editor"); err != nil {
		return score{}, err
	}
	if r.Amount <= 0 {
		return score{}, &opsocket.Error{
			Code: "INVALID_AMOUNT", Message: "amount must be positive",
			Details: map[string]any{"field": "amount"},
		}
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.scores[r.Room] += r.Amount
	state := score{r.Room, b.scores[r.Room]}
	b.socket.EmitEventToRoom(r.Room, "board.changed", state)
	return state, nil
}

func (b *board) AddThenDrop(ctx *opsocket.Ctx, r addRequest) (score, error) {
	state, err := b.Add(ctx, r)
	if err == nil {
		// Simulate losing the connection after the server applies a mutation
		// but before the client can receive its acknowledgement.
		b.socket.DisconnectSession(ctx.Principal().Claims["session_id"])
	}
	return state, err
}

func (b *board) Private(ctx *opsocket.Ctx, data binaryPayload) error {
	return ctx.EmitToThisConn("board.private", data)
}

func serve(socket *opsocket.Socket, assets string) error {
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	socket.AttachToFiberWithOptions(app, "/ws", opsocket.AttachOptions{
		AllowAnonymous:             true,
		RejectAuthenticationErrors: true,
		Authenticate: func(c *fiber.Ctx) (opsocket.Principal, error) {
			session := c.Cookies("fixture_session")
			switch session {
			case "":
				return opsocket.Principal{}, nil
			case "editor-a", "editor-b":
				return opsocket.Principal{
					Subject: "editor", Roles: []string{"editor"},
					Claims: map[string]string{"session_id": session},
				}, nil
			default:
				return opsocket.Principal{}, errors.New("invalid fixture session")
			}
		},
	})
	app.Get("/", func(c *fiber.Ctx) error {
		return c.Type("html").SendString(`<!doctype html><meta charset="utf-8"><title>opsocket test fixture</title><script type="module" src="/client.js"></script>`)
	})
	app.Get("/client.js", func(c *fiber.Ctx) error {
		return c.SendFile(filepath.Join(assets, "client.js"))
	})
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	defer listener.Close()
	fmt.Printf("http://%s\n", listener.Addr())
	return app.Listener(listener)
}

func main() {
	if len(os.Args) != 3 {
		log.Fatal("usage: fixture generate <contract.ts> | serve <asset-directory>")
	}
	socket := opsocket.NewSocket()
	if err := socket.RegisterRequestController("Board", &board{socket: socket, scores: make(map[string]int)}); err != nil {
		log.Fatal(err)
	}
	switch os.Args[1] {
	case "generate":
		file, err := os.Create(os.Args[2])
		if err != nil {
			log.Fatal(err)
		}
		if err := socket.WriteTypeScript(file, opsocket.TypeScriptSchema{
			Events: map[string]any{"board.changed": score{}, "board.private": binaryPayload{}},
		}); err != nil {
			log.Fatal(err)
		}
		if err := file.Close(); err != nil {
			log.Fatal(err)
		}
	case "serve":
		if err := serve(socket, os.Args[2]); err != nil {
			log.Fatal(err)
		}
	default:
		log.Fatalf("unknown fixture command %q", os.Args[1])
	}
}
