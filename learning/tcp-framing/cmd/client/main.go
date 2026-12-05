package main

import (
	"log"
	"net"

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

		// lets write this in simpler form

		// frame := make([]byte, 4+len(msg))

		// binary.BigEndian.PutUint32(frame[:4], uint32(len(msg)))

		// copy(frame[4:], []byte(msg))

		// _, err := conn.Write(frame)
		// conn.Write(frame)
		// conn.Write(frame)

		if err != nil {
			log.Println("Error writing message:", err)
			return
		}

		log.Println("Sent message:", msg)

		// time.Sleep(time.Second)
	}

}
