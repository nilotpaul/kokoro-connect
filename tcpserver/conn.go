package tcpserver

import (
	"io"
	"net"
)

type OurConn struct {
	ID   string
	Name string
	io.ReadWriteCloser
}

func NewConnFromNet(conn net.Conn) *OurConn {
	return &OurConn{
		ID:              conn.RemoteAddr().String(),
		ReadWriteCloser: conn,
	}
}
