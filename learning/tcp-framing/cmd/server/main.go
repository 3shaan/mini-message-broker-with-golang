package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"net"
)

func encodedMessage(message string) []byte {

	payload := []byte(message)

	frame := make([]byte, 4+len(payload))

	binary.BigEndian.PutUint32(frame[0:4], uint32(len(payload)))

	copy(frame[4:], payload)

	return frame

}

func decodeMessage(conn net.Conn) (string, error) {
	header := make([]byte, 4)

	_, err := io.ReadFull(conn, header)

	if err != nil {
		return "", err
	}

	const maxMessageLength = 1024 * 1024 // 1MB

	messageLength := binary.BigEndian.Uint32(header)

	if messageLength > maxMessageLength {
		return "", fmt.Errorf("message too long: %d", messageLength)
	}

	payload := make([]byte, messageLength)

	_, err = io.ReadFull(conn, payload)

	if err != nil {
		return "", err
	}

	return string(payload), nil

}

func main() {

	encoded := encodedMessage("HELLO")

	fmt.Println("encoded", encoded)

}
