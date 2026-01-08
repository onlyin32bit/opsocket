package opsocket

import (
	"context"
	"encoding/json"
	"log"
	"reflect"
	"sync"

	"github.com/gofiber/contrib/websocket"
	"github.com/google/uuid"
	"github.com/onlyin32bit/4t/internal/pkg/opsocket/protocol"
)

type controllerType struct {
	name     string
	handler  reflect.Value
	reqType  reflect.Type
	respType reflect.Type
}

type baseSocket struct {
	// builtInEvents
	clients      map[*websocket.Conn]*Client
	clientsMutex sync.RWMutex
	broadcast    chan broadcastMessage
	controllers  map[string]controllerType
}

func (s *baseSocket) writeJSON(conn *websocket.Conn, v interface{}) error {
	s.clientsMutex.RLock()
	client := s.clients[conn]
	s.clientsMutex.RUnlock()

	if client != nil {
		client.writeLock.Lock()
		defer client.writeLock.Unlock()
	}

	return conn.WriteJSON(v)
}

func (s *baseSocket) registerClient(c *websocket.Conn) {
	ctx := context.WithValue(context.Background(), ConnCtxKey, c)
	ctx, cancel := context.WithCancel(ctx)
	s.clientsMutex.Lock()
	s.clients[c] = &Client{
		ID:      uuid.NewString(),
		IsAlive: true,
		Ctx:     ctx,
		Cancel:  cancel,
	}
	s.clientsMutex.Unlock()
	// s.runOnConnection(c)
}

func (s *baseSocket) closeClient(c *websocket.Conn) {
	// client := s.clients[c]
	// if client != nil && client.cancel != nil {
	// 	client.cancel()
	// }
	// s.runOnDisconnection(c)
	s.clientsMutex.Lock()
	s.clients[c].Cancel()
	delete(s.clients, c)
	s.clientsMutex.Unlock()
	// s.runOnClose(c)
	c.Close()
}

type Socket struct{ *baseSocket }

func NewSocket() *Socket {
	bs := &baseSocket{
		clients:     make(map[*websocket.Conn]*Client),
		controllers: make(map[string]controllerType),
		broadcast:   make(chan broadcastMessage, 32),
	}
	return &Socket{bs}
}

func (s *Socket) RegisterRequestController(namespace string, ctrl any) {
	t := reflect.TypeOf(ctrl)
	v := reflect.ValueOf(ctrl)

	for i := 0; i < t.NumMethod(); i++ {
		m := t.Method(i)

		fullName := namespace + "." + m.Name

		reqType := m.Type.In(2)
		var resType reflect.Type
		if m.Type.NumOut() == 2 {
			resType = m.Type.Out(0)
		}

		s.controllers[fullName] = controllerType{
			name:     fullName,
			handler:  v.Method(i),
			reqType:  reqType,
			respType: resType,
		}
	}
}

func (s *Socket) HandleRequest(
	ctx *Ctx,
	req protocol.RequestPayload,
) {
	c, ok := s.controllers[req.Type]
	if !ok {
		ctx.ReplyError(req.ID, req.Type, "NOT_FOUND", "controller not found")
		return
	}

	// decode request
	arg := reflect.New(c.reqType).Interface()
	if err := json.Unmarshal(req.Data, arg); err != nil {
		ctx.ReplyError(req.ID, req.Type, "BAD_REQUEST", err.Error())
		return
	}

	// call method
	results := c.handler.Call([]reflect.Value{
		reflect.ValueOf(ctx),
		reflect.ValueOf(arg).Elem(),
	})

	// error handling
	if !results[len(results)-1].IsNil() {
		err := results[len(results)-1].Interface().(error)
		ctx.ReplyError(req.ID, req.Type, "FAILED", err.Error())
		return
	}

	// response
	if c.respType != nil {
		ctx.ReplyOK(req.ID, req.Type, results[0].Interface())
	} else {
		ctx.ReplyOK(req.ID, req.Type, nil)
	}
}

// func (s *Socket) AttachToFiber(r fiber.Router, path string) {
// 	r.Get(path, websocket.New(func(c *websocket.Conn) {

// 		s.registerClient(c)
// 		defer func() { s.closeClient(c) }()

// 		for {
// 			_, rawMsg, err := c.ReadMessage()
// 			if err != nil {
// 				// s.runOnError(c)
// 				break
// 			}

// 			var msg protocol.Envelope
// 			{
// 				err := json.Unmarshal(rawMsg, &msg)
// 				if err != nil {
// 					continue
// 				}
// 			}

// 			// event, action, _ := strings.Cut(msg.Event, ":")
// 			// if handlers, ok := s.eventHandlers[event]; ok {
// 			// 	if handler, exists := handlers[action]; exists {
// 			// 		handler(Ctx{Socket: s.baseSocket, Data: msg.Data, Conn: c})
// 			// 	}
// 			// }
// 			switch msg.Operation {
// 			case protocol.OperationAuthentication:
// 				// authentication flow implemented later
// 			case protocol.OperationRequest:
// 				var req protocol.RequestPayload
// 				if err := json.Unmarshal(msg.Data, &req); err != nil {
// 					// can't reply without parsed request id; just continue
// 					continue
// 				}
// 				s.HandleRequest(&Ctx{Socket: s.baseSocket, Conn: c}, req)
// 				// case protocol.OperationEvent:
// 				// 	var ev protocol.EventMessage
// 				// 	if err := json.Unmarshal(msg.Data, &ev); err != nil {
// 				// 		continue
// 				// 	}
// 				// 	parts := strings.SplitN(ev.Event, ":", 2)
// 				// 	eventName := parts[0]
// 				// 	action := ""
// 				// 	if len(parts) > 1 {
// 				// 		action = parts[1]
// 				// 	}
// 				// 	if handlers, ok := s.eventHandlers[eventName]; ok {
// 				// 		for _, h := range handlers {
// 				// 			h(Ctx{Socket: s.baseSocket, Data: ev.Data, Conn: c, Action: action})
// 				// 		}
// 				// 	}
// 			}
// 		}
// 	}, websocket.Config{
// 		RecoverHandler: s.recoverHandler(),
// 	}))
// 	go s.handleBroadcast()
// }

// EmitEvent broadcasts an event to all connected clients.
func (s *Socket) EmitEvent(event string, data interface{}) {
	var dataRaw json.RawMessage
	if data != nil {
		b, _ := json.Marshal(data)
		dataRaw = json.RawMessage(b)
	}
	s.baseSocket.EmitEvent(event, dataRaw)
}

func (s *Socket) recoverHandler() func(*websocket.Conn) {
	return func(c *websocket.Conn) {
		if err := recover(); err != nil {
			// s.runOnError(c)
			log.Println("recovered from panic in websocket:", err)
		}
	}
}
