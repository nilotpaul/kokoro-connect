package tcpserver

// not concurrent safe
type Room struct {
	ID      string
	clients map[string]*OurConn
}

func NewRoom(id string, c *OurConn) (*Room, error) {
	room := &Room{
		ID:      id,
		clients: make(map[string]*OurConn),
	}

	room.clients[c.ID] = c
	return room, nil
}

func (r *Room) AddClient(c *OurConn) error {
	r.clients[c.ID] = c
	return nil
}

func (r *Room) RemoveClient(c *OurConn) error {
	delete(r.clients, c.ID)
	return nil
}

func findRoomByClient(rooms map[string]*Room, c *OurConn) *Room {
	var room *Room
	for _, r := range rooms {
		if _, exists := r.clients[c.ID]; exists {
			room = r
			break
		}
	}
	return room
}
