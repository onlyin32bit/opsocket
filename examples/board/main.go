package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/onlyin32bit/opsocket"
)

const (
	boardRoom     = "scoreboard"
	sessionCookie = "opsocket_demo_session"
)

type state struct {
	Total int `json:"total"`
}

type incrementRequest struct {
	Amount int `json:"amount"`
}

type scoreboard struct {
	socket *opsocket.Socket
	mu     sync.Mutex
	total  int
}

func (b *scoreboard) Subscribe(ctx *opsocket.Ctx, _ struct{}) (state, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	// A reconnect starts with the current total, not a replay of old events.
	ctx.Join(boardRoom)
	return state{Total: b.total}, nil
}

func (b *scoreboard) Increment(ctx *opsocket.Ctx, req incrementRequest) (state, error) {
	if err := ctx.RequireRole("editor"); err != nil {
		return state{}, err
	}
	if req.Amount < 1 || req.Amount > 100 {
		return state{}, opsocket.NewError("INVALID_AMOUNT", "amount must be between 1 and 100")
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.total += req.Amount
	updated := state{Total: b.total}
	b.socket.EmitEventToRoom(boardRoom, "board.updated", updated)
	return updated, nil
}

func main() {
	port := flag.Int("port", 8082, "local HTTP port")
	generate := flag.Bool("generate", false, "write TypeScript to stdout and exit")
	flag.Parse()

	socket := opsocket.NewSocket()
	if err := socket.RegisterRequestController("Board", &scoreboard{socket: socket}); err != nil {
		log.Fatal(err)
	}
	if *generate {
		if err := socket.WriteTypeScript(os.Stdout, opsocket.TypeScriptSchema{
			Events: map[string]any{"board.updated": state{}},
		}); err != nil {
			log.Fatal(err)
		}
		return
	}

	var sessions sync.Map // session ID -> role
	app := fiber.New()
	// Demo only: callers pick their role. A real app should resolve roles
	// from a verified login and use Secure cookies over HTTPS.
	app.Put("/demo/session/:role", func(c *fiber.Ctx) error {
		role := c.Params("role")
		if role != "editor" && role != "viewer" {
			return fiber.ErrBadRequest
		}
		if previous := c.Cookies(sessionCookie); previous != "" {
			sessions.Delete(previous)
			socket.DisconnectSession(previous)
		}
		id := uuid.NewString()
		sessions.Store(id, strings.Clone(role))
		c.Cookie(&fiber.Cookie{Name: sessionCookie, Value: id, Path: "/", HTTPOnly: true, SameSite: "Strict"})
		return c.SendStatus(fiber.StatusNoContent)
	})
	app.Delete("/demo/session", func(c *fiber.Ctx) error {
		if id := c.Cookies(sessionCookie); id != "" {
			sessions.Delete(id)
			socket.DisconnectSession(id)
		}
		c.Cookie(&fiber.Cookie{Name: sessionCookie, Path: "/", HTTPOnly: true, SameSite: "Strict", MaxAge: -1})
		return c.SendStatus(fiber.StatusNoContent)
	})
	socket.AttachToFiberWithOptions(app, "/ws", opsocket.AttachOptions{
		Authenticate: func(c *fiber.Ctx) (opsocket.Principal, error) {
			id := strings.Clone(c.Cookies(sessionCookie))
			role, ok := sessions.Load(id)
			if !ok {
				return opsocket.Principal{}, errors.New("create a demo session first")
			}
			return opsocket.Principal{
				Subject: id, Roles: []string{role.(string)},
				Claims: map[string]string{"session_id": id},
			}, nil
		},
	})
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("opsocket scoreboard: create a demo viewer or editor session before connecting")
	})
	if err := app.Listen(fmt.Sprintf("127.0.0.1:%d", *port)); err != nil {
		log.Fatal(err)
	}
}
