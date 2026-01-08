package opsocket

import (
	"context"
	"encoding/json"

	"github.com/gofiber/contrib/websocket"
	"github.com/onlyin32bit/4t/internal/pkg/opsocket/protocol"
)

type Ctx struct {
	Socket *baseSocket
	Data   json.RawMessage
	Conn   *websocket.Conn
	Action string
}

func (c *Ctx) Unmarshal(v any) error {
	if c.Data == nil {
		return nil
	}
	return json.Unmarshal(c.Data, v)
}

func (c *Ctx) Context() context.Context {
	if c.Socket == nil || c.Conn == nil {
		return context.Background()
	}
	client := c.Socket.clients[c.Conn]
	if client == nil || client.Ctx == nil {
		return context.Background()
	}
	return client.Ctx
}

func (c *Ctx) ClientID() string {
	if c.Socket == nil || c.Conn == nil {
		return ""
	}
	client := c.Socket.clients[c.Conn]
	if client == nil {
		return ""
	}
	return client.ID
}

func (c *Ctx) EmitToThisConn(event string, data interface{}) error {
	if c.Socket == nil || c.Conn == nil {
		return nil
	}
	return c.Socket.emitTo(c.Conn, event, data)
}

func (c *Ctx) ReplyOK(requestID, requestType string, data interface{}) error {
	return c.Reply(requestID, requestType, &protocol.ResponseStatus{Ok: true}, data)
}

func (c *Ctx) ReplyError(requestID, requestType, code, message string) error {
	return c.Reply(requestID, requestType, &protocol.ResponseStatus{Code: code, Message: message}, nil)
}

func (c *Ctx) Reply(requestID string, requestType string, statusPayload *protocol.ResponseStatus, data interface{}) error {
	if c.Socket == nil || c.Conn == nil {
		return nil
	}

	var dataRaw json.RawMessage
	if data != nil {
		b, err := json.Marshal(data)
		if err != nil {
			return err
		}
		dataRaw = json.RawMessage(b)
	}

	var resp protocol.ResponsePayload
	if statusPayload != nil {
		resp = protocol.ResponsePayload{ID: requestID, Type: requestType, Status: statusPayload, Data: dataRaw}
	} else {
		resp = protocol.ResponsePayload{ID: requestID, Type: requestType, Data: dataRaw}
	}

	b, err := json.Marshal(resp)
	if err != nil {
		return err
	}

	env := protocol.Envelope{Operation: protocol.OperationResponse, Data: json.RawMessage(b)}

	if c.Socket == nil {
		return c.Conn.WriteJSON(env)
	}
	return c.Socket.writeJSON(c.Conn, env)
}
