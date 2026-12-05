package opsocket

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
)

// Map is a shorthand for a JSON object with arbitrary values.
type Map = map[string]any

// Event provides the name and JSON-compatible payload for a publication.
// Returning nil from Json omits the eventData field.
type Event interface {
	Name() string
	Json() any
}

type namedEvent struct {
	name    string
	payload any
}

func (e namedEvent) Name() string { return e.name }
func (e namedEvent) Json() any    { return e.payload }

// NewEvent creates an Event from a name and a JSON-compatible payload.
func NewEvent(name string, payload any) Event {
	return namedEvent{name: name, payload: payload}
}

type eventAdapter[T any] struct {
	name func() string
	json func() T
}

func (e eventAdapter[T]) Name() string { return e.name() }
func (e eventAdapter[T]) Json() any    { return e.json() }

// TypedEvent adapts an event whose Json method returns a concrete payload type
// to Event. Name and Json are called when the event is published.
func TypedEvent[T any](event interface {
	Name() string
	Json() T
}) Event {
	if isNilEvent(event) {
		return nil
	}
	return eventAdapter[T]{name: event.Name, json: event.Json}
}

func isNilEvent(event any) bool {
	v := reflect.ValueOf(event)
	return !v.IsValid() || (v.Kind() == reflect.Pointer && v.IsNil())
}

// EventPublication is a fluent selection of recipients for an event. Target
// methods return an updated selection without changing the original.
type EventPublication struct {
	ctx        *Ctx
	event      Event
	all, self  bool
	ids, rooms []string
}

// Event starts a publication on this handler's socket. Set at least one target
// before calling Publish.
func (c *Ctx) Event(event Event) EventPublication {
	return EventPublication{ctx: c, event: event}
}

// ToAll selects all connected clients on this socket, including the caller.
func (p EventPublication) ToAll() EventPublication {
	p.all = true
	return p
}

// ToSelf adds the calling connection to the selection.
func (p EventPublication) ToSelf() EventPublication {
	p.self = true
	return p
}

// ToID adds a connection by client ID, not by authenticated subject or session.
func (p EventPublication) ToID(id string) EventPublication {
	p.ids = append(slices.Clip(p.ids), id)
	return p
}

// ToRoom adds the connections that belong to room at publication time.
func (p EventPublication) ToRoom(room string) EventPublication {
	p.rooms = append(slices.Clip(p.rooms), room)
	return p
}

// Publish encodes the event and queues at most one copy per matching connection.
// It returns validation and encoding errors before queueing any frames. No
// matches is a successful no-op. A nil error does not confirm delivery; closed
// connections are skipped and overflowing queues disconnect their slow clients.
func (p EventPublication) Publish() error {
	if p.ctx == nil || p.ctx.Socket == nil {
		return errors.New("opsocket: event publication requires a socket context")
	}
	if !p.all && !p.self && len(p.ids) == 0 && len(p.rooms) == 0 {
		return errors.New("opsocket: event publication requires at least one target")
	}
	if slices.Contains(p.ids, "") || slices.Contains(p.rooms, "") {
		return errors.New("opsocket: event target ID or room must not be empty")
	}
	if isNilEvent(p.event) {
		return errors.New("opsocket: event must not be nil")
	}
	name := p.event.Name()
	if name == "" {
		return errors.New("opsocket: event name must not be empty")
	}
	var data json.RawMessage
	if payload := p.event.Json(); payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			return fmt.Errorf("opsocket: encode event %q: %w", name, err)
		}
		data = encoded
	}

	var self *Client
	if p.self {
		self = p.ctx.clientState()
	}
	socket := p.ctx.Socket
	targets := socket.snapshotClients(func(client *Client) bool {
		if p.all || client == self || slices.Contains(p.ids, client.ID) {
			return true
		}
		for _, room := range p.rooms {
			if client.inRoom(room) {
				return true
			}
		}
		return false
	})
	socket.fanOut(encodeEvent(name, data), targets)
	return nil
}
