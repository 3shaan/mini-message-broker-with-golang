package protocol

import (
	"bytes"
	"testing"
)

// this return atmost two byte per read
type chunkReader struct {
	reader *bytes.Reader
}

func (c *chunkReader) Read(p []byte) (int, error) {

	if len(p) > 2 {
		p = p[:2]
	}

	return c.reader.Read(p)
}

func TestFrameWithFragmentedReader(t *testing.T) {
	var buffer bytes.Buffer

	originalMessage := []byte("Hello, World!")

	// Write the frame to the buffer
	if err := WriteFrame(&buffer, originalMessage); err != nil {
		t.Fatalf("WriteFrame failed: %v", err)
	}

	// Use chunkReader to simulate fragmented reads
	chunkedReader := &chunkReader{reader: bytes.NewReader(buffer.Bytes())}

	// Read the frame from the chunked reader
	readMessage, err := ReadFrame(chunkedReader)
	if err != nil {
		t.Fatalf("ReadFrame failed: %v", err)
	}

	// Compare the original and read messages
	if !bytes.Equal(originalMessage, readMessage) {
		t.Fatalf("Messages do not match. Original: %s, Read: %s", originalMessage, readMessage)
	}

	t.Logf("Successfully read message: %s", readMessage)

}

// now test multiple frame msg in single stream

func TestMultipleFramesInSingleStream(t *testing.T) {
	var steam bytes.Buffer

	message := [][]byte{
		[]byte("Hello"),
		[]byte("World"),
		[]byte("Goodbye"),
	}

	// encode multiple frames into the stream

	for _, msg := range message {
		if err := WriteFrame(&steam, msg); err != nil {
			t.Fatalf("WriteFrame failed: %v", err)
		}
	}

	// decode multiple frames from the stream

	for _, originalMsg := range message {
		readMsg, err := ReadFrame(&steam)
		if err != nil {
			t.Fatalf("ReadFrame failed: %v", err)
		}

		if !bytes.Equal(originalMsg, readMsg) {
			t.Fatalf("Messages do not match. Original: %s, Read: %s", originalMsg, readMsg)
		}
		t.Logf("Successfully read message: %s", readMsg)
	}
}
