package main

import (
	"udp-broadcast/internal/udp"
)

func main() {
	l := udp.Listener{Port: 5005}
	if err := l.Start(); err != nil {
		panic(err)
	}
}
