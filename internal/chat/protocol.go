package chat

import (
	"fmt"
	"strings"
)

type Kind string

const (
	KindJoin    Kind = "JOIN"
	KindLeave   Kind = "LEAVE"
	KindMessage Kind = "MSG"
	KindWho     Kind = "WHO"
	KindHere    Kind = "HERE"
)

type Message struct {
	Kind     Kind
	SenderID string
	Text     string
}

func New(kind Kind, senderID, text string) Message {
	return Message{Kind: kind, SenderID: senderID, Text: text}
}

func Decode(data []byte) (Message, error) {
	parts := strings.SplitN(string(data), "|", 3)
	if len(parts) != 3 {
		return Message{}, fmt.Errorf("malformed message %q", string(data))
	}

	if parts[0] == "" {
		return Message{}, fmt.Errorf("empty message kind")
	}

	if parts[1] == "" {
		return Message{}, fmt.Errorf("empty sender id")
	}

	return Message{Kind: Kind(parts[0]), SenderID: parts[1], Text: parts[2]}, nil
}

func (m Message) Encode() []byte {
	return []byte(strings.Join([]string{string(m.Kind), m.SenderID, m.Text}, "|"))
}

func (m Message) Nick() string {
	if index := strings.IndexByte(m.SenderID, '#'); index >= 0 {
		return m.SenderID[:index]
	}

	return m.SenderID
}
