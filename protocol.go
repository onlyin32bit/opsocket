package opsocket

import "encoding/json"

type OperationCode uint8

const (
	OperationGreeting OperationCode = iota
	OperationAuthentication
	OperationEvent
	OperationRequest
	OperationResponse
)

// type ProtocolVersion uint8

// const (
// 	ProtocolV1 ProtocolVersion = 1
// )

type Envelope struct {
	Operation OperationCode   `json:"o"`
	Data      json.RawMessage `json:"d"`
}

type RequestPayload struct {
	ID   string          `json:"requestId"`
	Type string          `json:"requestType"`
	Data json.RawMessage `json:"requestData,omitempty"`
}

type AuthenticatePayload struct {
	ID   string          `json:"requestId"`
	Type string          `json:"requestType"`
	Data json.RawMessage `json:"requestData,omitempty"`
}

type ResponsePayload struct {
	ID     string          `json:"requestId"`
	Type   string          `json:"requestType"`
	Status ResponseStatus  `json:"requestStatus"`
	Data   json.RawMessage `json:"responseData,omitempty"`
}

type EventMessage struct {
	Event string          `json:"eventType"`
	Data  json.RawMessage `json:"eventData,omitempty"`
}

type ResponseStatus struct {
	Ok      bool   `json:"ok"`
	Code    string `json:"code"`
	Message string `json:"message,omitempty"`
}
