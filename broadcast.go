// package opsocket

// import (
// 	"context"

// 	"github.com/gofiber/contrib/websocket"
// )

// // target = nil -> broadcast to all clients
// type broadcastMessage struct {
// 	target  []*websocket.Conn
// 	message OutgoingMessage
// }

// func (s *baseSocket) handleBroadcast() {
//
//	for msg := range s.broadcast {
//		var conns []*websocket.Conn
//		if msg.target == nil {
//			s.clientsMutex.RLock()
//			conns = make([]*websocket.Conn, 0, len(s.clients))
//			for c := range s.clients {
//				conns = append(conns, c)
//			}
//			s.clientsMutex.RUnlock()
package opsocket

import (
	"encoding/json"
	"log"

	"github.com/gofiber/contrib/websocket"
	"github.com/onlyin32bit/4t/internal/pkg/opsocket/protocol"
)

type broadcastMessage struct {
	target   []*websocket.Conn
	envelope protocol.Envelope
}

func (s *baseSocket) handleBroadcast() {
	for msg := range s.broadcast {
		var conns []*websocket.Conn
		if msg.target == nil {
			s.clientsMutex.RLock()
			conns = make([]*websocket.Conn, 0, len(s.clients))
			for c := range s.clients {
				conns = append(conns, c)
			}
			s.clientsMutex.RUnlock()
		} else {
			conns = msg.target
		}

		for _, conn := range conns {
			if err := s.writeJSON(conn, msg.envelope); err != nil {
				log.Println("opsocket: broadcast write error, closing conn:", err)
				s.closeClient(conn)
			}
		}
	}
}

func (s *baseSocket) emitBroadcast(envelope protocol.Envelope, target []*websocket.Conn) {
	s.broadcast <- broadcastMessage{target: target, envelope: envelope}
}

func (s *baseSocket) EmitEvent(event string, data json.RawMessage) {
	em := protocol.EventMessage{Event: event, Data: data}
	b, _ := json.Marshal(em)
	env := protocol.Envelope{Operation: protocol.OperationEvent, Data: json.RawMessage(b)}
	s.emitBroadcast(env, nil)
}

func (s *baseSocket) emitTo(conn *websocket.Conn, event string, data interface{}) error {
	var dataRaw json.RawMessage
	if data != nil {
		b, err := json.Marshal(data)
		if err != nil {
			return err
		}
		dataRaw = json.RawMessage(b)
	}
	em := protocol.EventMessage{Event: event, Data: dataRaw}
	b, _ := json.Marshal(em)
	env := protocol.Envelope{Operation: protocol.OperationEvent, Data: json.RawMessage(b)}
	return s.writeJSON(conn, env)
}
