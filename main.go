package main

import (
	"bufio"
	"net"
	"strings"
	"sync"
)

type Cache struct {
	mu   sync.RWMutex
	data map[string]string
}

func NewCache() *Cache {
	return &Cache{
		data: make(map[string]string),
	}
}

func (c *Cache) Set(key, value string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.data[key] = value
}

func (c *Cache) Get(key string) (string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	val, ok := c.data[key]
	return val, ok
}

func main() {
	cache := NewCache()

	listener, _ := net.Listen("tcp", ":6379")

	for {
		conn, _ := listener.Accept()
		go handleConnection(conn, cache)
	}
}

func handleConnection(conn net.Conn, cache *Cache) {
	defer conn.Close()
	reader := bufio.NewReader(conn)

	for {
		message, _ := reader.ReadString('\n')
		parts := strings.Fields(strings.TrimSpace(message))

		if len(parts) == 0 {
			continue
		}

		command := strings.ToUpper(parts[0])
		switch command {
		case "SET":
			if len(parts) < 3 {
				continue
			}
			cache.Set(parts[1], parts[2])
			conn.Write([]byte("OK\r\n"))

		case "GET":
			if len(parts) < 2 {
				continue
			}
			val, ok := cache.Get(parts[1])
			if ok {
				conn.Write([]byte(val + "\r\n"))
			} else {
				conn.Write([]byte("(nil)\r\n"))
			}
		}

	}
}
