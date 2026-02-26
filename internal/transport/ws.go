package transport

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

// WSConn wraps a *websocket.Conn and implements the net.Conn interface.
type WSConn struct {
	conn *websocket.Conn
}

// Read reads a binary websocket message and copies it into b.
// It assumes that one websocket message corresponds to one Read call.
func (c *WSConn) Read(b []byte) (int, error) {
	msgType, msg, err := c.conn.ReadMessage()
	if err != nil {
		return 0, err
	}
	if msgType != websocket.BinaryMessage {
		return 0, fmt.Errorf("unexpected websocket message type: %d", msgType)
	}
	n := copy(b, msg)
	if n < len(msg) {
		// Message longer than buffer; return short buffer error.
		return n, io.ErrShortBuffer
	}
	return n, nil
}

// Write sends a binary websocket message containing b.
func (c *WSConn) Write(b []byte) (int, error) {
	if err := c.conn.WriteMessage(websocket.BinaryMessage, b); err != nil {
		return 0, err
	}
	return len(b), nil
}

// Close closes the underlying websocket connection.
func (c *WSConn) Close() error {
	return c.conn.Close()
}

// LocalAddr returns the local network address.
func (c *WSConn) LocalAddr() net.Addr {
	return c.conn.LocalAddr()
}

// RemoteAddr returns the remote network address.
func (c *WSConn) RemoteAddr() net.Addr {
	return c.conn.RemoteAddr()
}

// SetDeadline sets both read and write deadlines.
func (c *WSConn) SetDeadline(t time.Time) error {
	if err := c.conn.SetReadDeadline(t); err != nil {
		return err
	}
	return c.conn.SetWriteDeadline(t)
}

// SetReadDeadline sets the read deadline.
func (c *WSConn) SetReadDeadline(t time.Time) error {
	return c.conn.SetReadDeadline(t)
}

// SetWriteDeadline sets the write deadline.
func (c *WSConn) SetWriteDeadline(t time.Time) error {
	return c.conn.SetWriteDeadline(t)
}

// Dial connects to the given websocket URL and returns a WSConn.
func Dial(urlStr string) (*WSConn, error) {
	conn, _, err := websocket.DefaultDialer.Dial(urlStr, nil)
	if err != nil {
		return nil, err
	}
	return &WSConn{conn: conn}, nil
}

// Upgrader wraps websocket.Upgrader and provides an HTTP handler for upgrading.
type Upgrader struct {
	websocket.Upgrader
}

// NewUpgrader creates an Upgrader with default settings.
func NewUpgrader() *Upgrader {
	return &Upgrader{
		Upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin: func(r *http.Request) bool {
				return true
			},
		},
	}
}

// Upgrade upgrades the HTTP server connection to the WebSocket protocol
// and returns a WSConn.
func (u *Upgrader) Upgrade(w http.ResponseWriter, r *http.Request) (*WSConn, error) {
	conn, err := u.Upgrader.Upgrade(w, r, nil)
	if err != nil {
		return nil, err
	}
	return &WSConn{conn: conn}, nil
}

// ServeHTTP implements http.Handler. It upgrades the connection and
// immediately closes it after the upgrade. This can be replaced with
// custom logic as needed.
func (u *Upgrader) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	wsConn, err := u.Upgrade(w, r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer wsConn.Close()
	// Placeholder: actual application logic would go here.
}
