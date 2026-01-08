package opsocket

// type builtInEvents struct {
// 	onConnectHandlers    []ActionHandler
// 	onDisconnectHandlers []ActionHandler
// 	onCloseHandlers      []ActionHandler
// 	onErrorHandlers      []ActionHandler
// }

// type ActionHandler func(Ctx)
// type EventHandler map[string][]ActionHandler

// func (s *Socket) OnEvent(event string, handlers ...ActionHandler) {
// 	if s.eventHandlers == nil {
// 		s.eventHandlers = make(EventHandler)
// 	}
// 	s.eventHandlers[event] = append(s.eventHandlers[event], handlers...)
// }

// func Action(action string, fn ActionHandler) ActionHandler {
// 	return func(c Ctx) {
// 		if c.Action == action {
// 			fn(c)
// 		}
// 	}
// }

// func (s *Socket) OnConnection(h ActionHandler) { s.onConnectHandlers = append(s.onConnectHandlers, h) }
// func (s *Socket) OnDisconnection(h ActionHandler) {
// 	s.onDisconnectHandlers = append(s.onDisconnectHandlers, h)
// }
// func (s *Socket) OnClose(h ActionHandler) { s.onCloseHandlers = append(s.onCloseHandlers, h) }
// func (s *Socket) OnError(h ActionHandler) { s.onErrorHandlers = append(s.onErrorHandlers, h) }

// func (s *baseSocket) runOnConnection(c *websocket.Conn) {
// 	for _, f := range s.onConnectHandlers {
// 		f(Ctx{Socket: s, Conn: c})
// 	}
// }

// func (s *baseSocket) runOnDisconnection(c *websocket.Conn) {
// 	for _, f := range s.onDisconnectHandlers {
// 		f(Ctx{Socket: s, Conn: c})
// 	}
// }

// func (s *baseSocket) runOnClose(c *websocket.Conn) {
// 	for _, f := range s.onCloseHandlers {
// 		f(Ctx{Socket: s, Conn: c})
// 	}
// }

// func (s *baseSocket) runOnError(c *websocket.Conn) {
// 	for _, f := range s.onErrorHandlers {
// 		f(Ctx{Socket: s, Conn: c})
// 	}
// }
