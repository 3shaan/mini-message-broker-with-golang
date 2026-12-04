package main

import (
	"errors"
	"io"
	"log"
	"net"

	"github.com/3shaan/mini-message-broker-with-golang/learning/tcp-framing/internal/protocol"
)

func main() {
	listener, err := net.Listen("tcp", "0.0.0.0:9000")

	if err != nil {
		log.Fatal(err)
	}

	defer listener.Close()

	log.Println("Server is listening on port 9000")

	// for loop which will accept incoming connections
	for {
		conn, err := listener.Accept()

		if err != nil {
			log.Println("Error accepting connection:", err)
			continue
		}

		log.Println("Accepted new connection from", conn.RemoteAddr())

		// Handle the connection in a new goroutine
		go handleConnection(conn)
	}

}

// handleConnection handles the incoming connection
func handleConnection(conn net.Conn) {
	defer conn.Close()

	for {
		message, err := protocol.ReadFrame(conn)
		if err != nil {

			if errors.Is(err, io.EOF) {
				log.Println("Client disconnected:", conn.RemoteAddr())

			} else {
				log.Println("Error reading message:", err)

			}
			return
		}
		log.Printf(
			"Message from %s: %s",
			conn.RemoteAddr(),
			string(message),
		)
	}
}
