package tcpserver

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"strconv"
	"sync"
)

type TCPServer struct {
	listenAddr string
	ln         net.Listener
	quitch     chan struct{}
	msgch      chan *Message

	conns map[string]*OurConn
	mu    sync.Mutex

	rooms map[string]*Room
}

func New(port int) *TCPServer {
	return &TCPServer{
		listenAddr: ":" + strconv.Itoa(port),
		conns:      make(map[string]*OurConn),
		rooms:      make(map[string]*Room),
		msgch:      make(chan *Message, 256),
		quitch:     make(chan struct{}),
	}
}

func (s *TCPServer) Start() error {
	var err error
	s.ln, err = net.Listen("tcp", s.listenAddr)
	if err != nil {
		return err
	}
	fmt.Println("listening at", s.listenAddr)

	// loop
	go s.run()
	go s.acceptLoop()
	return nil
}

func (s *TCPServer) Stop() error {
	close(s.quitch)
	return s.ln.Close()
}

func (s *TCPServer) run() {
	for msg := range s.msgch {
		switch msg.Command {
		case CommandQuit:
			msg.Conn.Close()
		case CommandCleanup:
			if err := s.cleanupConnState(msg.Conn); err != nil {
				log.Printf("%s error: %+v\n", CommandCleanup, err)
			}
		case CommandNick:
			if err := handleCommandNick(msg); err != nil {
				log.Printf("%s error: %v\n", CommandNick, err)
			}
		case CommandCreateRoom:
			if err := handleCommandCreateRoom(s.rooms, msg); err != nil {
				log.Printf("%s error: %+v\n", CommandCreateRoom, err)
			}
		case CommandGetStats:
			if err := handleCommandGetStats(s.rooms, msg); err != nil {
				log.Printf("%s error: %+v\n", CommandGetStats, err)
			}
		case CommandJoin:
			if err := handleCommandJoin(s.rooms, msg); err != nil {
				log.Printf("%s error: %+v\n", CommandJoin, err)
			}
		case CommandMessage:
			if err := handleCommandMessage(s.rooms, msg); err != nil {
				log.Printf("%s error: %+v\n", CommandMessage, err)
			}
		case CommandEasterEgg:
			if err := handleEasterEggCommand(msg); err != nil {
				log.Printf("%s error: %+v\n", CommandEasterEgg, err)
			}
		}
	}
}

func (s *TCPServer) acceptLoop() {
	for {
		conn, err := s.ln.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return
			}
			fmt.Println("accept error:", err)
			continue
		}

		log.Println("new connection:", conn.RemoteAddr())

		c := NewConnFromNet(conn)
		if err := showStartupMessage(c); err != nil {
			log.Println("startup message write error:", err)
		}

		s.mu.Lock()
		s.conns[c.ID] = c
		s.mu.Unlock()

		go s.handleConnection(c)
	}
}

func (s *TCPServer) handleConnection(c *OurConn) {
	defer func(c *OurConn) {
		s.msgch <- NewCleanupMessage(c)
	}(c)

	for {
		select {
		case <-s.quitch:
			return
		default:
			buf := make([]byte, 1024)
			n, err := c.Read(buf)
			if err != nil {
				log.Printf("connection -> %s read error: %+v\n", c.ID, err)
				return
			}

			data := buf[:n]
			parsedMsg, err := ParseCommandMessage(data)
			if err != nil {
				writeStringTo(c, "system", err.Error())
				continue
			}

			s.msgch <- NewMessage(c, *parsedMsg)
		}
	}
}

func (s *TCPServer) cleanupConnState(c *OurConn) error {
	defer func(c *OurConn) {
		log.Printf("%s disconnected & cleaned up\n", c.ID)
	}(c)

	delete(s.conns, c.ID)
	room := findRoomByClient(s.rooms, c)
	if room != nil {
		if err := room.RemoveClient(c); err != nil {
			return err
		}
	}

	return c.Close()
}

func makeNotifyAllWriter(conns map[string]*OurConn, current *OurConn) io.Writer {
	writers := make([]io.Writer, 0, len(conns))

	for _, c := range conns {
		if current == nil {
			writers = append(writers, c)
		} else {
			if c.ID != current.ID {
				writers = append(writers, c)
			}
		}
	}

	return io.MultiWriter(writers...)
}
