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
	// remove common invisible chars and spaces
	addr = strings.TrimSpace(addr)
	addr = strings.Map(func(r rune) rune {
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' {
			return -1
		}
		if r < 32 || r == 127 {
			return -1
		}
		return r
	}, addr)
	addr = strings.TrimPrefix(addr, "tcp://")
	addr = strings.TrimPrefix(addr, "TCP://")
	addr = strings.TrimPrefix(addr, "http://")
	addr = strings.TrimPrefix(addr, "https://")
	addr = strings.Trim(addr, "/")
	addr = strings.ReplaceAll(addr, ",", ":")
	addr = strings.ReplaceAll(addr, ";", ":")
	if addr == "" {
		return "", fmt.Errorf("address is empty")
	}

	host, port, err := net.SplitHostPort(addr)
	if err == nil {
		host = strings.TrimSpace(host)
		port = strings.TrimSpace(port)
		if host == "" {
			host = "127.0.0.1"
		}
		if port == "" {
			port = defaultPort
		}
		return net.JoinHostPort(host, port), nil
	}

	// No port provided (common case: raw IP like 26.x.x.x)
	trimmed := strings.Trim(addr, "[]")
	if strings.Count(trimmed, ":") > 1 {
		// likely IPv6 without brackets/port
		return net.JoinHostPort(trimmed, defaultPort), nil
	}
	// host only (no colon) or malformed
	if !strings.Contains(trimmed, ":") {
		return net.JoinHostPort(trimmed, defaultPort), nil
	}
	// one colon but SplitHostPort failed (e.g. bad format) - try host:port split manually
	parts := strings.SplitN(trimmed, ":", 2)
	if len(parts) == 2 && parts[0] != "" && parts[1] != "" {
		return net.JoinHostPort(parts[0], parts[1]), nil
	}
	return "", fmt.Errorf("invalid address: %s", addr)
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
