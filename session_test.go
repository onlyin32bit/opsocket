package opsocket

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	clientws "github.com/fasthttp/websocket"
	"github.com/gofiber/fiber/v2"
	"github.com/onlyin32bit/opsocket/protocol"
)

func readDisconnect(t *testing.T, conn *clientws.Conn) error {
	t.Helper()
	if err := conn.SetReadDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	_, frame, err := conn.ReadMessage()
	if err == nil {
		t.Fatalf("expected disconnect, received frame %s", frame)
	}
	var networkError net.Error
	if errors.As(err, &networkError) && networkError.Timeout() {
		t.Fatalf("connection did not close before deadline: %v", err)
	}
	return err
}

func TestAuthenticatedOnlyRejectsMissingIdentity(t *testing.T) {
	cases := []struct {
		name         string
		authenticate Authenticator
		view         string
	}{
		{name: "missing authenticator"},
		{name: "empty principal", authenticate: func(*fiber.Ctx) (Principal, error) { return Principal{}, nil }},
		{name: "public downgrade", authenticate: func(*fiber.Ctx) (Principal, error) {
			return Principal{Subject: "editor"}, nil
		}, view: "?view=public"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			url := serveSocket(t, NewSocket(), AttachOptions{Authenticate: tc.authenticate})
			dialer := clientws.Dialer{HandshakeTimeout: 3 * time.Second}
			conn, resp, err := dialer.Dial(url+tc.view, nil)
			if conn != nil {
				defer conn.Close()
			}
			if resp != nil {
				defer resp.Body.Close()
			}
			if err == nil || resp == nil || resp.StatusCode != http.StatusUnauthorized {
				t.Fatalf("expected handshake rejection with 401, got response %v, error %v", resp, err)
			}
		})
	}
}

func TestDisconnectSessionClosesOnlyMatchingSockets(t *testing.T) {
	s := NewSocket()
	url := serveSocket(t, s, AttachOptions{
		Authenticate: func(c *fiber.Ctx) (Principal, error) {
			return Principal{Subject: "same-user", Claims: map[string]string{
				"session_id": strings.Clone(c.Query("session")),
			}}, nil
		},
	})
	firstConn, first := dialSocket(t, url+"?session=one")
	secondConn, second := dialSocket(t, url+"?session=one")
	other, _ := dialSocket(t, url+"?session=two")

	s.DisconnectSession("one")
	for _, greeting := range []protocol.GreetingPayload{first, second} {
		if clientByID(s, greeting.ClientID) != nil {
			t.Fatalf("disconnected client %s is still registered", greeting.ClientID)
		}
	}
	readDisconnect(t, firstConn)
	readDisconnect(t, secondConn)
	s.EmitEvent("App.StillConnected", nil)
	if event := readTestPayload[protocol.EventMessage](t, other, protocol.OperationEvent); event.Event != "App.StillConnected" {
		t.Fatalf("unexpected surviving session event: %q", event.Event)
	}
}

func TestExpiredSessionClosesSocketAndCancelsClientContext(t *testing.T) {
	s := NewSocket()
	var valid atomic.Bool
	valid.Store(true)
	validated := make(chan string, 1)
	url := serveSocket(t, s, AttachOptions{
		Authenticate: func(*fiber.Ctx) (Principal, error) { return Principal{Subject: "member"}, nil },
		ValidateAuthenticated: func(_ context.Context, principal Principal) bool {
			select {
			case validated <- principal.Subject:
			default:
			}
			return valid.Load()
		},
		AuthCheckInterval: 10 * time.Millisecond,
	})
	conn, greeting := dialSocket(t, url)
	client := clientByID(s, greeting.ClientID)
	if client == nil || !greeting.Authenticated {
		t.Fatalf("expected registered authenticated client: %+v", greeting)
	}
	select {
	case subject := <-validated:
		if subject != "member" {
			t.Fatalf("validator received subject %q, want member", subject)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("session was not checked")
	}
	if client.Ctx.Err() != nil {
		t.Fatal("valid session was disconnected")
	}
	valid.Store(false)
	select {
	case <-client.Ctx.Done():
	case <-time.After(3 * time.Second):
		t.Fatal("expired session context was not canceled")
	}
	if !errors.Is(client.Ctx.Err(), context.Canceled) {
		t.Fatalf("expired session context not canceled: %v", client.Ctx.Err())
	}
	readDisconnect(t, conn)
}

func TestWebSocketReadLimitClosesOversizedConnection(t *testing.T) {
	s := NewSocket()
	url := serveSocket(t, s, AttachOptions{AllowAnonymous: true, ReadLimit: 128})
	oversized, _ := dialSocket(t, url)
	healthy, _ := dialSocket(t, url)
	if err := oversized.WriteMessage(clientws.TextMessage, []byte(strings.Repeat("x", 129))); err != nil {
		t.Fatal(err)
	}
	if err := readDisconnect(t, oversized); !clientws.IsCloseError(err, clientws.CloseMessageTooBig) {
		t.Fatalf("expected message-too-big close, got %v", err)
	}
	s.EmitEvent("App.StillConnected", nil)
	if event := readTestPayload[protocol.EventMessage](t, healthy, protocol.OperationEvent); event.Event != "App.StillConnected" {
		t.Fatalf("unexpected healthy session event: %q", event.Event)
	}
}
