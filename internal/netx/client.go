package netx

import (
	"bufio"
	"fmt"
	"net"
	"strings"

	"langame/internal/protocol"
)

type Client struct {
	conn net.Conn
	out  chan []byte
	In   chan protocol.Envelope
	Done chan struct{}
}

func NormalizeAddr(addr string, defaultPort string) (string, error) {
	addr = strings.TrimSpace(addr)
	addr = strings.TrimPrefix(addr, "tcp://")
	addr = strings.TrimPrefix(addr, "http://")
	addr = strings.TrimPrefix(addr, "https://")
	addr = strings.Trim(addr, "/")
	if addr == "" {
		return "", fmt.Errorf("address is empty")
	}
	// If user pasted host + space + port
	if strings.Count(addr, " ") == 1 && !strings.Contains(addr, "[") {
		parts := strings.Fields(addr)
		if len(parts) == 2 && !strings.Contains(parts[0], ":") {
			addr = net.JoinHostPort(parts[0], parts[1])
		}
	}
	host, port, err := net.SplitHostPort(addr)
	if err == nil {
		if host == "" {
			host = "127.0.0.1"
		}
		if port == "" {
			port = defaultPort
		}
		return net.JoinHostPort(host, port), nil
	}
	// No port provided (common case: raw IP like 26.x.x.x)
	if strings.Contains(err.Error(), "missing port") {
		trimmed := strings.Trim(addr, "[]")
		if strings.Contains(trimmed, ":") {
			// likely IPv6 without brackets
			return net.JoinHostPort(trimmed, defaultPort), nil
		}
		return net.JoinHostPort(trimmed, defaultPort), nil
	}
	// Bare host:port-ish but SplitHostPort failed differently; try adding default port
	if !strings.Contains(addr, ":") {
		return net.JoinHostPort(addr, defaultPort), nil
	}
	return "", err
}

func Dial(addr string) (*Client, error) {
	normalized, err := NormalizeAddr(addr, "7777")
	if err != nil {
		return nil, err
	}
	conn, err := net.Dial("tcp", normalized)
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
