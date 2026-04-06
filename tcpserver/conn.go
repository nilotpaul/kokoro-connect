package tcpserver

import (
	"io"
	"net"
)

type OurConn struct {
	ID   string
	Nick string
	io.ReadWriteCloser
}

func NewConnFromNet(conn net.Conn) *OurConn {
	return &OurConn{
		ID:              conn.RemoteAddr().String(),
		Nick:            "user-" + randomID(conn.RemoteAddr().String()),
		ReadWriteCloser: conn,
	}
}
