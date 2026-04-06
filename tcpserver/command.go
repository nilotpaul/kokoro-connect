package tcpserver

import (
	"fmt"
	"strings"
)

type CommandType uint8

const (
	CommandNick CommandType = iota
	CommandCreateRoom
	CommandJoin
	CommandMessage
	CommandQuit
	CommandCleanup
)

var (
	commandToString = map[CommandType]string{
		CommandNick:       "/nick",
		CommandCreateRoom: "/create",
		CommandJoin:       "/join",
		CommandMessage:    "/msg",
		CommandQuit:       "/quit",
		CommandCleanup:    "/cleanup",
	}
	stringToCommand = map[string]CommandType{
		"/nick":    CommandNick,
		"/create":  CommandCreateRoom,
		"/join":    CommandJoin,
		"/msg":     CommandMessage,
		"/quit":    CommandQuit,
		"/cleanup": CommandCleanup,
	}
)

func (ct CommandType) String() string {
	return commandToString[ct]
}

type Message struct {
	Conn *OurConn
	ParsedMessage
}

type ParsedMessage struct {
	Command CommandType
	Payload []byte
}

func NewMessage(c *OurConn, msg ParsedMessage) *Message {
	return &Message{
		Conn:          c,
		ParsedMessage: msg,
	}
}

func NewCleanupMessage(c *OurConn) *Message {
	return &Message{
		Conn: c,
		ParsedMessage: ParsedMessage{
			Command: CommandCleanup,
		},
	}
}

func ParseCommandMessage(raw []byte) (*ParsedMessage, error) {
	if len(raw) == 0 {
		return nil, fmt.Errorf("invalid command")
	}

	s := strings.TrimSpace(string(raw))
	if !strings.HasPrefix(s, "/") {
		return &ParsedMessage{
			Command: CommandMessage,
			Payload: raw,
		}, nil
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

	return &ParsedMessage{
		Command: cmd,
		Payload: []byte(data),
	}, nil
}

func handleCommandNick(msg *Message) error {
	nickname := strings.TrimSpace(string(msg.Payload))
	if len(nickname) == 0 {
		return writeStringTo(msg.Conn, "system", "nickname is required")
	}
	msg.Conn.Nick = nickname

	return writeStringTo(msg.Conn, "system", "nickname changed to "+nickname)
}

func handleCommandCreateRoom(rooms map[string]*Room, msg *Message) error {
	id := strings.TrimSpace(string(msg.Payload))
	if len(id) == 0 {
		return writeStringTo(msg.Conn, "system", "room id is required")
	}

	room, err := NewRoom(id, msg.Conn)
	if err != nil {
		return writeStringTo(msg.Conn, "system", err.Error())
	}

	_, exists := rooms[room.ID]
	if exists {
		return writeStringTo(msg.Conn, "system", "room exists")
	}

	rooms[room.ID] = room

	return writeStringTo(msg.Conn, "system", fmt.Sprintf("room %s created:)", room.ID))
}

func handleCommandJoin(rooms map[string]*Room, msg *Message) error {
	id := strings.TrimSpace(string(msg.Payload))
	if len(id) == 0 {
		return writeStringTo(msg.Conn, "system", "room id is required")
	}

	room, ok := rooms[id]
	if !ok {
		return writeStringTo(msg.Conn, "system", "room not found:(")
	}

	if err := room.AddClient(msg.Conn); err != nil {
		return writeStringTo(msg.Conn, "system", err.Error())
	}

	return writeStringTo(msg.Conn, "system", "welcome to "+room.ID)
}

func handleCommandMessage(rooms map[string]*Room, msg *Message) error {
	payloadStr := string(msg.Payload)
	payloadStr = strings.TrimSpace(payloadStr)
	if len(payloadStr) == 0 {
		return nil
	}

	var room *Room
	for _, r := range rooms {
		if _, exists := r.clients[msg.Conn.ID]; exists {
			room = r
			break
		}
	}

	if room == nil {
		return writeStringTo(msg.Conn, "system", "you are not in a room:(")
	}

	w := makeNotifyAllWriter(room.clients, nil)
	return writeStringTo(w, msg.Conn.Nick, payloadStr)
}
