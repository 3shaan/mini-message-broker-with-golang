package protocol

import (
	"encoding/binary"
	"fmt"
	"io"
)

const maxFrameSize = 1024 * 1024 // 1MB

func WriteFrame(w io.Writer, payload []byte) error {

	if len(payload) > maxFrameSize {
		return fmt.Errorf("payload too large: %d", len(payload))
	}

	var header [4]byte

	binary.BigEndian.PutUint32(header[:], uint32(len(payload)))

	if err := writeAll(w, header[:]); err != nil {
		return err
	}

	if err := writeAll(w, payload); err != nil {
		return err
	}

	return nil

}

func ReadFrame(r io.Reader) ([]byte, error) {
	var header [4]byte

	_, err := io.ReadFull(r, header[:])
	if err != nil {
		return nil, err
	}

	frameSize := binary.BigEndian.Uint32(header[:])
	if frameSize > maxFrameSize {
		return nil, fmt.Errorf("frame too large: %d", frameSize)
	}

	payload := make([]byte, int(frameSize))
	_, err = io.ReadFull(r, payload)
	if err != nil {
		return nil, err
	}

	return payload, nil
}

// write function

func writeAll(w io.Writer, data []byte) error {

	for len(data) > 0 {
		n, err := w.Write(data)

		if err != nil {
			return err
		}

		if n == 0 {
			return io.ErrShortWrite
		}

		data = data[n:]
	}

	return nil
}
