package udp

import (
	"fmt"
	"net"
)

type Listener struct {
	Port int
}

func (l *Listener) Start() error {
	addr := net.UDPAddr{
		Port: l.Port,
		IP:   net.IPv4zero,
	}

	conn, err := net.ListenUDP("udp", &addr)
	if err != nil {
		return fmt.Errorf("failed to listen: %w", err)
	}
	defer conn.Close()

	buf := make([]byte, 1024)
	fmt.Println("Listening for UDP broadcasts on port", l.Port)

	for {
		n, remoteAddr, err := conn.ReadFromUDP(buf)
		if err != nil {
			fmt.Println("Error receiving:", err)
			continue
		}
		fmt.Printf("Received from %s: %s\n", remoteAddr, string(buf[:n]))
	}
}
