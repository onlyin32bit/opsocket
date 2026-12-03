package main

import (
	"flag"
	"fmt"
	"log"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/onlyin32bit/opsocket"
)

type roomRequest struct {
	Room string `json:"room"`
}

type message struct {
	Room string `json:"room"`
	Text string `json:"text"`
}

type chat struct {
	socket *opsocket.Socket
}

func chatRoom(name string) (string, error) {
	switch name {
	case "general", "random":
		return "chat:" + name, nil
	default:
		return "", opsocket.NewError("UNKNOWN_ROOM", "use general or random")
	}
}

func (*chat) Join(ctx *opsocket.Ctx, req roomRequest) error {
	room, err := chatRoom(req.Room)
	if err != nil {
		return err
	}
	ctx.Join(room)
	return nil
}

func (*chat) Leave(ctx *opsocket.Ctx, req roomRequest) error {
	room, err := chatRoom(req.Room)
	if err != nil {
		return err
	}
	ctx.Leave(room)
	return nil
}

func (c *chat) Send(_ *opsocket.Ctx, req message) error {
	room, err := chatRoom(req.Room)
	if err != nil {
		return err
	}
	req.Text = strings.TrimSpace(req.Text)
	if req.Text == "" || len(req.Text) > 500 {
		return opsocket.NewError("INVALID_MESSAGE", "text must be 1 to 500 bytes")
	}
	c.socket.EmitEventToRoom(room, "chat.message", req)
	return nil
}

func main() {
	port := flag.Int("port", 8081, "local HTTP port")
	flag.Parse()

	socket := opsocket.NewSocket()
	if err := socket.RegisterRequestController("Chat", &chat{socket: socket}); err != nil {
		log.Fatal(err)
	}
	app := fiber.New()
	socket.AttachToFiber(app, "/ws")
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("opsocket public chat: connect to /ws and join general or random")
	})
	if err := app.Listen(fmt.Sprintf("127.0.0.1:%d", *port)); err != nil {
		log.Fatal(err)
	}
}
