package opsocket

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	clientws "github.com/fasthttp/websocket"
	"github.com/gofiber/fiber/v2"
	"github.com/onlyin32bit/opsocket/protocol"
)

type operationMessage struct {
	Value string `json:"value"`
}

type wireController struct{}

func (*wireController) Echo(_ *Ctx, req operationMessage) (operationMessage, error) {
	return req, nil
}

func (*wireController) Conflict(_ *Ctx, _ struct{}) error {
	return fmt.Errorf("update failed: %w", &Error{
		Code: "CONFLICT", Message: "version changed", Retryable: true, Version: 7,
		Details: map[string]any{"resource": "document"},
	})
}

func (*wireController) Internal(_ *Ctx, _ struct{}) error {
	return errors.New("private error details")
}

func (*wireController) Panic(_ *Ctx, _ struct{}) error {
	panic("private panic details")
}

func (*wireController) InvalidResponse(_ *Ctx, _ struct{}) (any, error) {
	return make(chan int), nil
}

func (*wireController) InvalidErrorDetails(_ *Ctx, _ struct{}) error {
	return &Error{Code: "EXAMPLE", Message: "private details", Details: map[string]any{"value": func() {}}}
}

func (*wireController) Join(ctx *Ctx, req operationMessage) error {
	if err := ctx.RequireRole("member"); err != nil {
		return err
	}
	ctx.Join(req.Value)
	return nil
}

func (*wireController) Leave(ctx *Ctx, req operationMessage) error {
	ctx.Leave(req.Value)
	return nil
}

func (*wireController) Private(ctx *Ctx, req operationMessage) error {
	return ctx.EmitToThisConn("App.Private", req)
}

func registerWireController(t *testing.T, s *Socket) {
	t.Helper()
	if err := s.RegisterRequestController("App", &wireController{}); err != nil {
		t.Fatal(err)
	}
}

func sendTestRequest(t *testing.T, conn *clientws.Conn, id, operation, data string) {
	t.Helper()
	payload, err := json.Marshal(protocol.RequestPayload{ID: id, Type: operation, Data: json.RawMessage(data)})
	if err != nil {
		t.Fatal(err)
	}
	if err := conn.SetWriteDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if err := conn.WriteJSON(protocol.Envelope{Operation: protocol.OperationRequest, Data: payload}); err != nil {
		t.Fatal(err)
	}
}

func readTestPayload[T any](t *testing.T, conn *clientws.Conn, operation protocol.OperationCode) T {
	t.Helper()
	if err := conn.SetReadDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	var envelope protocol.Envelope
	if err := conn.ReadJSON(&envelope); err != nil {
		t.Fatal(err)
	}
	if envelope.Operation != operation {
		t.Fatalf("got operation %d (%s), want %d", envelope.Operation, envelope.Data, operation)
	}
	var payload T
	if err := json.Unmarshal(envelope.Data, &payload); err != nil {
		t.Fatalf("decode operation %d payload %s: %v", operation, envelope.Data, err)
	}
	return payload
}

func readTestResponse(t *testing.T, conn *clientws.Conn, id, operation string) protocol.ResponsePayload {
	t.Helper()
	resp := readTestPayload[protocol.ResponsePayload](t, conn, protocol.OperationResponse)
	if resp.ID != id || resp.Type != operation || resp.Status == nil {
		t.Fatalf("invalid reply for %s/%s: %+v", id, operation, resp)
	}
	return resp
}

func TestWebSocketOperationReplies(t *testing.T) {
	s := NewSocket()
	registerWireController(t, s)
	decorate := func(label string) Middleware {
		return func(operation string, next OperationHandler) OperationHandler {
			return func(ctx *Ctx, data json.RawMessage) (any, error) {
				result, err := next(ctx, data)
				if operation != "App.Echo" || err != nil {
					return result, err
				}
				echo := result.(operationMessage)
				echo.Value = label + "(" + echo.Value + ")"
				return echo, nil
			}
		}
	}
	s.Use(decorate("outer"), decorate("inner"))
	conn, _ := dialSocket(t, serveSocket(t, s, AttachOptions{AllowAnonymous: true}))

	cases := []struct {
		name, operation, data, wantCode, wantMessage, wantValue string
	}{
		{name: "middleware order", operation: "App.Echo", data: `{"value":"hello"}`, wantValue: "outer(inner(hello))"},
		{name: "unknown operation", operation: "App.Missing", wantCode: "NOT_FOUND", wantMessage: "controller not found"},
		{name: "unknown field", operation: "App.Echo", data: `{"typo":true}`, wantCode: "BAD_REQUEST", wantMessage: `unknown field "typo"`},
		{name: "wrong type", operation: "App.Echo", data: `{"value":42}`, wantCode: "BAD_REQUEST", wantMessage: "cannot unmarshal number"},
		{name: "wrapped structured error", operation: "App.Conflict", wantCode: "CONFLICT", wantMessage: "version changed"},
		{name: "internal error is redacted", operation: "App.Internal", wantCode: "INTERNAL", wantMessage: "operation failed"},
		{name: "role required", operation: "App.Join", data: `{"value":"project"}`, wantCode: "FORBIDDEN", wantMessage: "insufficient permissions"},
		{name: "panic is redacted", operation: "App.Panic", wantCode: "INTERNAL", wantMessage: "operation failed"},
		{name: "same connection works after panic", operation: "App.Echo", data: `{"value":"again"}`, wantValue: "outer(inner(again))"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			id := t.Name()
			sendTestRequest(t, conn, id, tc.operation, tc.data)
			resp := readTestResponse(t, conn, id, tc.operation)
			status := resp.Status
			if status.Ok != (tc.wantCode == "") || status.Code != tc.wantCode || !strings.Contains(status.Message, tc.wantMessage) {
				t.Fatalf("status = %+v, want code %q and message containing %q", status, tc.wantCode, tc.wantMessage)
			}
			if tc.wantCode != "" {
				if len(resp.Data) != 0 {
					t.Fatalf("error reply included unexpected data: %s", resp.Data)
				}
				if tc.wantCode == "INTERNAL" && status.Message != "operation failed" {
					t.Fatalf("internal error was not redacted: %s", status.Message)
				}
				if tc.wantCode == "CONFLICT" && (!status.Retryable || status.Version != 7 || status.Details["resource"] != "document") {
					t.Fatalf("structured error metadata lost: %+v", status)
				}
				return
			}
			var result operationMessage
			if err := json.Unmarshal(resp.Data, &result); err != nil || result.Value != tc.wantValue {
				t.Fatalf("result = %s (%v), want value %q", resp.Data, err, tc.wantValue)
			}
		})
	}
}

func TestUnencodableRepliesReturnInternalErrorAndKeepConnectionOpen(t *testing.T) {
	s := NewSocket()
	registerWireController(t, s)
	for _, operation := range []string{"App.InvalidResponse", "App.InvalidErrorDetails"} {
		t.Run(operation, func(t *testing.T) {
			conn, _ := dialSocket(t, serveSocket(t, s, AttachOptions{AllowAnonymous: true}))
			sendTestRequest(t, conn, "1", operation, "")
			resp := readTestResponse(t, conn, "1", operation)
			if resp.Status.Ok || resp.Status.Code != "INTERNAL" || resp.Status.Message != "operation failed" ||
				len(resp.Data) != 0 || len(resp.Status.Details) != 0 {
				t.Fatalf("expected a redacted INTERNAL reply, got %+v (%s)", resp.Status, resp.Data)
			}

			sendTestRequest(t, conn, "2", "App.Echo", `{"value":"still connected"}`)
			echo := readTestResponse(t, conn, "2", "App.Echo")
			if !echo.Status.Ok || string(echo.Data) != `{"value":"still connected"}` {
				t.Fatalf("follow-up reply = %+v (%s)", echo.Status, echo.Data)
			}
		})
	}
}

func TestWebSocketRoomAndPrivateEventDelivery(t *testing.T) {
	s := NewSocket()
	registerWireController(t, s)
	url := serveSocket(t, s, AttachOptions{
		Authenticate: func(*fiber.Ctx) (Principal, error) {
			return Principal{Subject: "user", Roles: []string{"member"}}, nil
		},
	})
	subscriber, _ := dialSocket(t, url)
	other, _ := dialSocket(t, url)
	call := func(id, operation string) {
		t.Helper()
		sendTestRequest(t, subscriber, id, operation, `{"value":"project"}`)
		resp := readTestResponse(t, subscriber, id, operation)
		if !resp.Status.Ok || len(resp.Data) != 0 {
			t.Fatalf("%s did not acknowledge without data: %+v (%s)", operation, resp.Status, resp.Data)
		}
	}
	expectEvent := func(conn *clientws.Conn, want string) {
		t.Helper()
		event := readTestPayload[protocol.EventMessage](t, conn, protocol.OperationEvent)
		if event.Event != want {
			t.Fatalf("event = %q, want %q", event.Event, want)
		}
	}

	call("1", "App.Join")
	if size := s.RoomSize("project"); size != 1 {
		t.Fatalf("room size after join = %d, want 1", size)
	}
	s.EmitEventToRoom("project", "App.Room", nil)
	expectEvent(subscriber, "App.Room")

	sendTestRequest(t, subscriber, "2", "App.Private", `{"value":"personal"}`)
	event := readTestPayload[protocol.EventMessage](t, subscriber, protocol.OperationEvent)
	if event.Event != "App.Private" || string(event.Data) != `{"value":"personal"}` {
		t.Fatalf("unexpected private event: %s (%s)", event.Event, event.Data)
	}
	if resp := readTestResponse(t, subscriber, "2", "App.Private"); !resp.Status.Ok {
		t.Fatalf("private send failed: %+v", resp.Status)
	}

	call("3", "App.Leave")
	if size := s.RoomSize("project"); size != 0 {
		t.Fatalf("room size after leave = %d, want 0", size)
	}
	s.EmitEventToRoom("project", "App.Room", nil)
	// The broadcast is a barrier: neither connection should have a prior event queued.
	s.EmitEvent("App.Barrier", nil)
	expectEvent(subscriber, "App.Barrier")
	expectEvent(other, "App.Barrier")
}
