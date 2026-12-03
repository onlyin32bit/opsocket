package main

import (
	"flag"
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/onlyin32bit/opsocket"
)

type sayRequest struct {
	Name string `json:"name"`
}

type greeting struct {
	Message string `json:"message"`
}

type hello struct {
	socket *opsocket.Socket
}

func (h *hello) Say(_ *opsocket.Ctx, req sayRequest) (greeting, error) {
	if req.Name == "" {
		return greeting{}, opsocket.NewError("NAME_REQUIRED", "name is required")
	}
	g := greeting{Message: "Hello, " + req.Name + "!"}
	h.socket.EmitEvent("hello.greeted", g)
	return g, nil
}

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "HTTP listen address")
	generate := flag.Bool("generate", false, "write the TypeScript contract to stdout and exit")
	flag.Parse()

	socket := opsocket.NewSocket()
	if err := socket.RegisterRequestController("Hello", &hello{socket: socket}); err != nil {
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

	app := fiber.New()
	socket.AttachToFiber(app, "/ws")
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("opsocket quick start: open the browser console to connect to /ws")
	})
	if err := app.Listen(*addr); err != nil {
		log.Fatal(err)
	}
}
