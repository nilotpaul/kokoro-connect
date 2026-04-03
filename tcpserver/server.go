package tcpserver

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"strconv"
	"strings"
	"sync"
)

type TCPServer struct {
	listenAddr string
	ln         net.Listener
	quitch     chan struct{}

	conns map[string]*OurConn
	mu    sync.Mutex
}

func New(port int) *TCPServer {
	return &TCPServer{
		listenAddr: ":" + strconv.Itoa(port),
		conns:      make(map[string]*OurConn),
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
	go s.acceptLoop()
	return nil
}

func (s *TCPServer) Stop() error {
	close(s.quitch)
	return s.ln.Close()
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

		c := NewConnFromNet(conn)
		if err := showStartupMessage(c); err != nil {
			log.Println("startup message write error:", err)
		}

		log.Println("new connection:", conn.RemoteAddr())

		s.mu.Lock()
		s.conns[c.ID] = c
		s.mu.Unlock()

		go s.handleConnection(c)
	}
}

func (s *TCPServer) handleConnection(c *OurConn) {
	defer func() {
		c.Close()
		s.mu.Lock()
		delete(s.conns, c.ID)
		s.mu.Unlock()
	}()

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
			msg, err := ParseCommandMessage(data)
			if err != nil {
				c.Write([]byte(err.Error() + "\n"))
				continue
			}

			s.handleCommand(c, msg)
		}
	}
}

func (s *TCPServer) handleCommand(c *OurConn, msg *Message) error {
	switch msg.Command {
	case CommandQuit:
		// close will remove the conn from map
		// TODO: maybe change this?
		c.Close()
		return nil
	case CommandNick:
		name := strings.TrimSpace(string(msg.Payload))
		if len(name) == 0 {
			_, err := c.Write([]byte("no nickname given:(\n"))
			return err
		}
		c.Name = name
		_, err := c.Write([]byte(fmt.Sprintf("Nickname changed to %s!\n", name)))
		return err
	default:
		return fmt.Errorf("invalid command")
	}
}

func makeNotifyAllWriter(conns map[string]*OurConn, current *OurConn) io.Writer {
	writers := make([]io.Writer, 0, len(conns))

	for _, c := range conns {
		if c.ID != current.ID {
			writers = append(writers, c)
		}
	}

	return io.MultiWriter(writers...)
}
