package opsocket

import (
	"errors"
	"fmt"
	"strings"

	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
)

const defaultSocketPath = "/ws"

// Config configures the standalone server started by Listen. The zero value
// uses /ws and does not allow anonymous connections.
type Config struct {
	// Path is the WebSocket route. An empty path uses /ws.
	Path string
	// AllowAnonymous explicitly permits upgrades without an authenticated principal.
	AllowAnonymous bool
	// Authenticate resolves the principal during the upgrade. It is required
	// unless AllowAnonymous is true.
	Authenticate Authenticator
}

// DefaultConfig returns a new standalone configuration. Set Authenticate or
// enable AllowAnonymous before calling Listen.
func DefaultConfig() Config { return Config{Path: defaultSocketPath} }

// New creates a socket without starting a server. The configuration applies
// only to Listen; callers mounting the socket on an existing Fiber app still
// choose their path and options through AttachToFiber or AttachToFiberWithOptions.
func New(config Config) *Socket {
	if config.Path == "" {
		config.Path = defaultSocketPath
	}
	return &Socket{
		baseSocket: &baseSocket{
			clients:     make(map[*websocket.Conn]*Client),
			controllers: make(map[string]controllerType),
		},
		config: config,
	}
}

// Register registers a controller under namespace. Register all controllers
// before serving requests.
func (s *Socket) Register(namespace string, controller any) error {
	return s.RegisterRequestController(namespace, controller)
}

// Listen starts a standalone HTTP server at addr and serves the configured
// WebSocket route. It blocks until the server stops or encounters an error.
func (s *Socket) Listen(addr string) error {
	app, err := s.standaloneApp()
	if err != nil {
		return err
	}
	return app.Listen(addr)
}

func (s *Socket) standaloneApp() (*fiber.App, error) {
	if s == nil || s.baseSocket == nil {
		return nil, errors.New("opsocket: Listen requires an initialized socket")
	}
	if !s.config.AllowAnonymous && s.config.Authenticate == nil {
		return nil, errors.New("opsocket: Listen requires Config.Authenticate or explicit Config.AllowAnonymous")
	}
	if !strings.HasPrefix(s.config.Path, "/") {
		return nil, fmt.Errorf("opsocket: WebSocket path %q must start with /", s.config.Path)
	}
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	s.AttachToFiberWithOptions(app, s.config.Path, AttachOptions{
		Authenticate:   s.config.Authenticate,
		AllowAnonymous: s.config.AllowAnonymous,
	})
	return app, nil
}
