package core

import (
	"net"
	"sync/atomic"
)

type WSConn struct {
	conn  net.Conn
	state atomic.Value
}
