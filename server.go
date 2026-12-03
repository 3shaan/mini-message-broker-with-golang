package main

import (
	"log"
	"net"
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

func handleConnection(conn net.Conn) {
	defer conn.Close()

	log.Println("Handling connection from", conn.RemoteAddr())

	buffer := make([]byte, 1024)

	for {
		n, err := conn.Read(buffer)
		if err != nil {
			log.Println("Error reading from connection:", err)
			return
		}

		data := buffer[:n]
		log.Printf("Received data: %s", string(data))

		// Echo the data back to the client
		_, err = conn.Write(data)
		if err != nil {
			log.Println("Error writing to connection:", err)
			return
		}
	}
}
