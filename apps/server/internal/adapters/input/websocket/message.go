package websocket

import "encoding/json"

type MessageType string

const (
	MessageTypeNotification MessageType = "notification"
	MessageTypePing         MessageType = "ping"
	MessageTypePong         MessageType = "pong"
	MessageTypeError        MessageType = "error"
	MessageTypeSubscribe    MessageType = "subscribe"
	MessageTypeUnsubscribe  MessageType = "unsubscribe"
)

type Message struct {
	Type    MessageType     `json:"type"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

type ErrorPayload struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type SubscribePayload struct {
	UserID string `json:"user_id"`
}

func NewNotificationMessage(payload interface{}) (*Message, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	return &Message{
		Type:    MessageTypeNotification,
		Payload: data,
	}, nil
}

func NewErrorMessage(code, message string) (*Message, error) {
	data, err := json.Marshal(ErrorPayload{
		Code:    code,
		Message: message,
	})
	if err != nil {
		return nil, err
	}
	return &Message{
		Type:    MessageTypeError,
		Payload: data,
	}, nil
}

func NewPongMessage() *Message {
	return &Message{
		Type: MessageTypePong,
	}
}
