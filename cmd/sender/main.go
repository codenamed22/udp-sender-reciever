package main

import (
	"time"
	"udp-broadcast/internal/udp"
)

func main() {
	b := udp.Broadcaster{
		Addr:    "255.255.255.255:5005",
		Message: "Hello, UDP Broadcast!",
		Delay:   2 * time.Second,
	}
	if err := b.Start(); err != nil {
		panic(err)
	}
}
