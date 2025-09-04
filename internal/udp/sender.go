package udp

import (
	"fmt"
	"net"
	"time"
)

type Broadcaster struct {
	Addr    string
	Message string
	Delay   time.Duration
}

func (b *Broadcaster) Start() error {
	conn, err := net.Dial("udp", b.Addr)
	if err != nil {
		return fmt.Errorf("failed to dial: %w", err)
	}
	defer conn.Close()

	for {
		_, err := conn.Write([]byte(b.Message))
		if err != nil {
			fmt.Println("Error sending:", err)
		} else {
			fmt.Println("Sent:", b.Message)
		}
		time.Sleep(b.Delay)
	}
}
