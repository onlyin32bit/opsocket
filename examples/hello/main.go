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
