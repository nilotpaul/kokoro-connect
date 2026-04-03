package tcpserver

import (
	"fmt"
	"strings"
)

type CommandType uint8

const (
	CommandNick CommandType = iota
	CommandRooms
	CommandMessage
	CommandQuit
)

var (
	commandToString = map[CommandType]string{
		CommandNick:    "/nick",
		CommandRooms:   "/rooms",
		CommandMessage: "/msg",
		CommandQuit:    "/quit",
	}
	stringToCommand = map[string]CommandType{
		"/nick":  CommandNick,
		"/rooms": CommandRooms,
		"/msg":   CommandMessage,
		"/quit":  CommandQuit,
	}
)

func (ct CommandType) String() string {
	switch ct {
	case CommandNick:
		return "/nick"
	case CommandRooms:
		return "/rooms"
	case CommandMessage:
		return "/msg"
	case CommandQuit:
		return "/quit"
	default:
		return ""
	}
}

type Message struct {
	Command CommandType
	Payload []byte
}

func NewMessage(cType CommandType, payload []byte) *Message {
	return &Message{
		Command: cType,
		Payload: payload,
	}
}

func ParseCommandMessage(raw []byte) (*Message, error) {
	if len(raw) == 0 {
		return nil, fmt.Errorf("invalid command")
	}

	s := strings.TrimSpace(string(raw))
	if !strings.HasPrefix(s, "/") {
		return NewMessage(CommandMessage, raw), nil
	}

	parts := strings.SplitN(s, " ", 2)

	cmdStr := parts[0]
	var data string
	if len(parts) > 1 {
		data = parts[1]
	}

	cmd, ok := stringToCommand[cmdStr]
	if !ok {
		return nil, fmt.Errorf("invalid command")
	}

	msg := NewMessage(cmd, []byte(data))
	return msg, nil
}
