package service

import (
	"net"
	"sync"
)

// net/http releases hijacked CONNECT sockets from its own connection tracking.
// Keep them owned by capture until they close or the capture is stopped.
type trackedCaptureListener struct {
	net.Listener
	mu     sync.Mutex
	closed bool
	conns  map[*captureConn]struct{}
}

func newCaptureListener(listener net.Listener) *trackedCaptureListener {
	return &trackedCaptureListener{Listener: listener, conns: make(map[*captureConn]struct{})}
}

func (l *trackedCaptureListener) Accept() (net.Conn, error) {
	conn, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		_ = conn.Close()
		return nil, net.ErrClosed
	}
	tracked := &captureConn{Conn: conn, owner: l}
	l.conns[tracked] = struct{}{}
	return tracked, nil
}

func (l *trackedCaptureListener) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		return nil
	}
	l.closed = true
	err := l.Listener.Close()
	for conn := range l.conns {
		_ = conn.Conn.Close()
	}
	clear(l.conns)
	return err
}

type captureConn struct {
	net.Conn
	owner *trackedCaptureListener
}

func (c *captureConn) Close() error {
	c.owner.mu.Lock()
	delete(c.owner.conns, c)
	c.owner.mu.Unlock()
	return c.Conn.Close()
}
