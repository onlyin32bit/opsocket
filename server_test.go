package opsocket

import (
	"bytes"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestStandaloneDefaults(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.Path != "/ws" || cfg.AllowAnonymous || cfg.Authenticate != nil {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	if zero := New(Config{}).config; zero.Path != cfg.Path || zero.AllowAnonymous || zero.Authenticate != nil {
		t.Fatalf("zero-value Config does not use the safe defaults: %+v", zero)
	}
	cfg.AllowAnonymous = true
	s := New(cfg)
	cfg.Path = "/other"
	cfg.AllowAnonymous = false
	if !s.config.AllowAnonymous || s.config.Path != "/ws" {
		t.Fatalf("New did not keep a copy of its configuration: %+v", s.config)
	}
	if DefaultConfig().AllowAnonymous {
		t.Fatal("changing one configuration must not enable anonymous access globally")
	}
}

func TestStandaloneRegisterWithoutListening(t *testing.T) {
	s := New(DefaultConfig())
	if err := s.Register("Demo", TestController{}); err == nil {
		t.Fatal("Register accepted a non-pointer controller")
	}
	if err := s.Register("Demo", &TestController{}); err != nil {
		t.Fatal(err)
	}
	if err := s.Register("Demo", &TestController{}); err == nil || !strings.Contains(err.Error(), "duplicate operation") {
		t.Fatalf("Register did not reject a duplicate controller: %v", err)
	}
	var types bytes.Buffer
	if err := s.WriteTypeScript(&types, TypeScriptSchema{}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(types.String(), "'Demo.Test1':") {
		t.Fatal("standalone registration was not visible to TypeScript generation")
	}
}

func TestStandaloneListenValidationAndBindError(t *testing.T) {
	occupied, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer occupied.Close()
	addr := occupied.Addr().String()

	if err := New(Config{}).Listen(addr); err == nil || !strings.Contains(err.Error(), "Config.Authenticate") {
		t.Fatalf("Listen should reject missing authentication before binding: %v", err)
	}
	if err := New(Config{Path: "socket", AllowAnonymous: true}).Listen(addr); err == nil || !strings.Contains(err.Error(), "must start with /") {
		t.Fatalf("Listen should reject an invalid path before binding: %v", err)
	}
	var opErr *net.OpError
	if err := New(Config{AllowAnonymous: true}).Listen(addr); !errors.As(err, &opErr) || opErr.Op != "listen" {
		t.Fatalf("Listen should return the bind error: %v", err)
	}
}

func TestStandaloneMountsConfiguredPathAndUsesAuthenticator(t *testing.T) {
	anonymous, err := New(Config{AllowAnonymous: true}).standaloneApp()
	if err != nil {
		t.Fatal(err)
	}
	private, err := New(Config{
		Path: "/socket",
		Authenticate: func(c *fiber.Ctx) (Principal, error) {
			if c.Get("Authorization") != "test-session" {
				return Principal{}, errors.New("invalid session")
			}
			return Principal{Subject: "reader"}, nil
		},
	}).standaloneApp()
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name   string
		app    *fiber.App
		path   string
		token  string
		status int
	}{
		{"anonymous default path", anonymous, "/ws", "", http.StatusUpgradeRequired},
		{"custom path replaces default", private, "/ws", "", http.StatusNotFound},
		{"missing session rejected", private, "/socket", "", http.StatusUnauthorized},
		{"authenticated custom path", private, "/socket", "test-session", http.StatusUpgradeRequired},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "http://localhost"+tc.path, nil)
			req.Header.Set("Authorization", tc.token)
			resp, err := tc.app.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			if resp.StatusCode != tc.status {
				t.Fatalf("GET %s = %d, want %d", tc.path, resp.StatusCode, tc.status)
			}
		})
	}
}
