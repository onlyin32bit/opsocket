package protocol

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestWireEnvelopes(t *testing.T) {
	cases := []struct {
		name    string
		op      OperationCode
		payload any
		wire    string
	}{
		{
			name: "greeting", op: OperationGreeting,
			payload: GreetingPayload{ProtocolVersion: 1, ClientID: "c1", ServerTime: 12},
			wire:    `{"o":0,"d":{"protocol_version":1,"client_id":"c1","server_time":12,"authenticated":false}}`,
		},
		{
			name: "event", op: OperationEvent,
			payload: EventMessage{Event: "App.Changed", Data: json.RawMessage(`{"id":2}`)},
			wire:    `{"o":2,"d":{"eventType":"App.Changed","eventData":{"id":2}}}`,
		},
		{
			name: "request without data", op: OperationRequest,
			payload: RequestPayload{ID: "r1", Type: "App.List"},
			wire:    `{"o":3,"d":{"requestId":"r1","requestType":"App.List"}}`,
		},
		{
			name: "response", op: OperationResponse,
			payload: ResponsePayload{ID: "r1", Type: "App.List", Status: &ResponseStatus{Ok: true}, Data: json.RawMessage(`[]`)},
			wire:    `{"o":4,"d":{"requestId":"r1","requestType":"App.List","requestStatus":{"ok":true},"responseData":[]}}`,
		},
		{
			name: "request with data", op: OperationRequest,
			payload: RequestPayload{ID: "r2", Type: "App.Update", Data: json.RawMessage(`{"id":2}`)},
			wire:    `{"o":3,"d":{"requestId":"r2","requestType":"App.Update","requestData":{"id":2}}}`,
		},
		{
			name: "error response", op: OperationResponse,
			payload: ResponsePayload{ID: "r2", Type: "App.Update", Status: &ResponseStatus{
				Code: "CONFLICT", Message: "version changed", Retryable: true, Version: 7,
				Details: map[string]any{"resource": "document"},
			}},
			wire: `{"o":4,"d":{"requestId":"r2","requestType":"App.Update","requestStatus":{"ok":false,"code":"CONFLICT","message":"version changed","details":{"resource":"document"},"retryable":true,"version":7}}}`,
		},
		{
			name: "heartbeat", op: OperationHeartbeat,
			payload: HeartbeatPayload{ClientTime: 11, ServerTime: 12},
			wire:    `{"o":5,"d":{"server_time":12,"client_time":11}}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			payload, err := json.Marshal(tc.payload)
			if err != nil {
				t.Fatal(err)
			}
			wire, err := json.Marshal(Envelope{Operation: tc.op, Data: payload})
			if err != nil {
				t.Fatal(err)
			}
			var gotWire, wantWire any
			if err := json.Unmarshal(wire, &gotWire); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(tc.wire), &wantWire); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(gotWire, wantWire) {
				t.Fatalf("marshal = %s, want %s", wire, tc.wire)
			}
			var envelope Envelope
			if err := json.Unmarshal([]byte(tc.wire), &envelope); err != nil || envelope.Operation != tc.op {
				t.Fatalf("unexpected decoded envelope: %+v (%v)", envelope, err)
			}
			decoded := reflect.New(reflect.TypeOf(tc.payload))
			if err := json.Unmarshal(envelope.Data, decoded.Interface()); err != nil || !reflect.DeepEqual(decoded.Elem().Interface(), tc.payload) {
				t.Fatalf("decoded payload = %+v (%v), want %+v", decoded.Elem().Interface(), err, tc.payload)
			}
		})
	}
}
