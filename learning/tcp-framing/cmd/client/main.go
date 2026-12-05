package main

import (
	"log"
	"net"
	"time"

	"github.com/3shaan/mini-message-broker-with-golang/learning/tcp-framing/internal/protocol"
)

func main() {

	conn, err := net.Dial("tcp", "127.0.0.1:9000")

	if err != nil {
		log.Fatal("connection failed", err)
	}

	defer conn.Close()

	log.Println("Connected to broker/server")

	message := []string{
		"Hello, Server!",
		"This is a test message.",
		"Goodbye, Server!",
	}

	for _, msg := range message {
		err := protocol.WriteFrame(conn, []byte(msg))

		if err != nil {
			log.Println("Error writing message:", err)
			return
		}

		log.Println("Sent message:", msg)

		time.Sleep(time.Second)
	}

}
