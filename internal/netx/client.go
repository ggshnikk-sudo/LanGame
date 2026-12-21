package netx

import (
	"bufio"
	"net"

	"langame/internal/protocol"
)

type Client struct {
	conn net.Conn
	out  chan []byte
	In   chan protocol.Envelope
	Done chan struct{}
}

func Dial(addr string) (*Client, error) {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return nil, err
	}
	c := &Client{
		conn: conn,
		out:  make(chan []byte, 32),
		In:   make(chan protocol.Envelope, 32),
		Done: make(chan struct{}),
	}
	go c.writeLoop()
	go c.readLoop()
	return c, nil
}

func (c *Client) writeLoop() {
	for msg := range c.out {
		if _, err := c.conn.Write(msg); err != nil {
			return
		}
	}
}

func (c *Client) readLoop() {
	defer close(c.Done)
	scanner := bufio.NewScanner(c.conn)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		env, err := protocol.Decode(scanner.Bytes())
		if err != nil {
			continue
		}
		c.In <- env
	}
}

func (c *Client) Send(t protocol.Type, v any) error {
	msg, err := protocol.Encode(t, v)
	if err != nil {
		return err
	}
	c.out <- msg
	return nil
}

func (c *Client) Close() error {
	return c.conn.Close()
}
