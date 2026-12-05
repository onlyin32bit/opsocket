package opsocket

import (
	"encoding/json"
	"errors"
	"slices"
	"testing"

	clientws "github.com/fasthttp/websocket"
	"github.com/onlyin32bit/opsocket/protocol"
)

func TestEventPublicationTargets(t *testing.T) {
	s := NewSocket()
	caller := queuedClient(s, "editors")
	peer := queuedClient(s, "editors", "members")
	member := queuedClient(s, "members")
	outside := queuedClient(s)
	clients := []*Client{caller, peer, member, outside}
	for i, id := range []string{"caller", "peer", "member", "outside"} {
		clients[i].ID = id
	}
	ctx := &Ctx{Socket: s.baseSocket, Conn: caller.conn, client: caller}
	draft := ctx.Event(NewEvent("board.changed", Map{"total": 5}))
	missing := draft.ToID("missing-1").ToID("missing-2").ToID("missing-3")
	callerBranch := missing.ToID("caller")
	peerBranch := missing.ToID("peer")

	for _, tc := range []struct {
		name string
		pub  EventPublication
		want []string
	}{
		{"all includes caller", draft.ToAll(), []string{"caller", "peer", "member", "outside"}},
		{"self", draft.ToSelf(), []string{"caller"}},
		{"connection ID", draft.ToID("outside"), []string{"outside"}},
		{"room", draft.ToRoom("members"), []string{"peer", "member"}},
		{"combined targets are deduplicated", draft.ToSelf().ToID("caller").ToID("peer").ToRoom("editors").ToRoom("members"), []string{"caller", "peer", "member"}},
		{"branch retains its own ID", callerBranch, []string{"caller"}},
		{"second branch retains its own ID", peerBranch, []string{"peer"}},
		{"no matches", missing.ToRoom("absent"), nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.pub.Publish(); err != nil {
				t.Fatal(err)
			}
			for _, client := range clients {
				if !slices.Contains(tc.want, client.ID) {
					if n := len(client.send); n != 0 {
						t.Fatalf("nonrecipient %s received %d frames", client.ID, n)
					}
					continue
				}
				if n := len(client.send); n != 1 {
					t.Fatalf("recipient %s received %d frames, want 1", client.ID, n)
				}
				ev := readQueuedEvent(t, client)
				if ev.Event != "board.changed" || string(ev.Data) != `{"total":5}` {
					t.Fatalf("recipient %s got %s %s", client.ID, ev.Event, ev.Data)
				}
			}
		})
	}
}

func TestEventPublicationRejectsInvalidEventsBeforeQueueing(t *testing.T) {
	s := NewSocket()
	client := queuedClient(s)
	ctx := &Ctx{Socket: s.baseSocket, client: client}
	draft := ctx.Event(NewEvent("notice", nil))
	var nilEvent *namedEvent
	var nilTyped *changedEvent
	for _, tc := range []struct {
		name string
		pub  EventPublication
	}{
		{"missing socket", (&Ctx{}).Event(NewEvent("notice", nil)).ToAll()},
		{"missing target", draft},
		{"empty ID", draft.ToAll().ToID("")},
		{"empty room", draft.ToRoom("")},
		{"nil event", ctx.Event(nil).ToAll()},
		{"nil event pointer", ctx.Event(nilEvent).ToAll()},
		{"nil typed event pointer", ctx.Event(TypedEvent(nilTyped)).ToAll()},
		{"empty name", ctx.Event(NewEvent("", nil)).ToAll()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.pub.Publish(); err == nil {
				t.Fatal("expected validation error")
			}
			if len(client.send) != 0 {
				t.Fatal("validation failure queued a frame")
			}
		})
	}

	var unsupported *json.UnsupportedTypeError
	err := ctx.Event(NewEvent("notice", make(chan int))).ToAll().Publish()
	if !errors.As(err, &unsupported) {
		t.Fatalf("expected wrapped JSON error, got %v", err)
	}
	if len(client.send) != 0 {
		t.Fatal("encoding failure queued a frame")
	}
	if err := draft.ToAll().Publish(); err != nil {
		t.Fatal(err)
	}
	if ev := readQueuedEvent(t, client); ev.Event != "notice" || ev.Data != nil {
		t.Fatalf("nil payload should omit eventData; got %+v", ev)
	}
}

type countedEventPayload struct{ marshals int }

func (p *countedEventPayload) MarshalJSON() ([]byte, error) {
	p.marshals++
	return []byte(`{"ready":true}`), nil
}

func TestEventPublicationEncodesOnceAndKeepsHealthyRecipients(t *testing.T) {
	s := NewSocket()
	full := queuedClient(s)
	first := queuedClient(s)
	second := queuedClient(s)
	for range cap(full.send) {
		full.send <- []byte(`{}`)
	}
	payload := &countedEventPayload{}
	ctx := &Ctx{Socket: s.baseSocket, client: first}
	if err := ctx.Event(NewEvent("ready", payload)).ToAll().Publish(); err != nil {
		t.Fatal(err)
	}
	if payload.marshals != 1 {
		t.Fatalf("payload marshaled %d times, want 1", payload.marshals)
	}
	if !full.closed {
		t.Fatal("full queue should disconnect the slow client")
	}
	for _, client := range []*Client{first, second} {
		if ev := readQueuedEvent(t, client); ev.Event != "ready" || string(ev.Data) != `{"ready":true}` {
			t.Fatalf("healthy client received %+v", ev)
		}
	}
}

type changedPayload struct {
	Total int `json:"total"`
}

type changedEvent struct{ payload changedPayload }

func (e changedEvent) Name() string         { return "board.changed" }
func (e changedEvent) Json() changedPayload { return e.payload }

type eventController struct{}

func (*eventController) Notify(ctx *Ctx, recipient string) error {
	return ctx.Event(TypedEvent(changedEvent{changedPayload{Total: 5}})).ToSelf().ToID(recipient).Publish()
}

func TestEventPublicationFromLiveHandler(t *testing.T) {
	s := NewSocket()
	if err := s.RegisterRequestController("Board", &eventController{}); err != nil {
		t.Fatal(err)
	}
	url := serveSocket(t, s, AttachOptions{AllowAnonymous: true})
	caller, _ := dialSocket(t, url)
	peer, peerGreeting := dialSocket(t, url)
	data, err := json.Marshal(peerGreeting.ClientID)
	if err != nil {
		t.Fatal(err)
	}
	request, err := json.Marshal(protocol.RequestPayload{ID: "r1", Type: "Board.Notify", Data: data})
	if err != nil {
		t.Fatal(err)
	}
	if err := caller.WriteJSON(protocol.Envelope{Operation: protocol.OperationRequest, Data: request}); err != nil {
		t.Fatal(err)
	}
	for _, conn := range []*clientws.Conn{caller, peer} {
		var env protocol.Envelope
		if err := conn.ReadJSON(&env); err != nil || env.Operation != protocol.OperationEvent {
			t.Fatalf("read typed event: operation=%v error=%v", env.Operation, err)
		}
		var ev protocol.EventMessage
		if err := json.Unmarshal(env.Data, &ev); err != nil || ev.Event != "board.changed" || string(ev.Data) != `{"total":5}` {
			t.Fatalf("typed event = %+v, error=%v", ev, err)
		}
	}
	var env protocol.Envelope
	if err := caller.ReadJSON(&env); err != nil || env.Operation != protocol.OperationResponse {
		t.Fatalf("read response after event: operation=%v error=%v", env.Operation, err)
	}
	var reply protocol.ResponsePayload
	if err := json.Unmarshal(env.Data, &reply); err != nil || reply.ID != "r1" || !reply.Status.Ok {
		t.Fatalf("operation reply = %+v, error=%v", reply, err)
	}
}
