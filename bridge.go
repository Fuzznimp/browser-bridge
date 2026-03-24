package main

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sync"
)

// bridge holds the mutex protecting stdin/stdout communication
// with the browser extension.
type bridge struct {
	mu sync.Mutex
}

// readMessage reads a native messaging message from the browser extension.
// Format: 4-byte little-endian length + UTF-8 JSON payload.
func readMessage(r io.Reader) (map[string]any, error) {
	var length uint32
	if err := binary.Read(r, binary.LittleEndian, &length); err != nil {
		return nil, err
	}

	data := make([]byte, length)
	if _, err := io.ReadFull(r, data); err != nil {
		return nil, err
	}

	var msg map[string]any
	return msg, json.Unmarshal(data, &msg)
}

// writeMessage writes a native messaging message to the browser extension.
func writeMessage(w io.Writer, msg any) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	if err := binary.Write(w, binary.LittleEndian, uint32(len(data))); err != nil {
		return err
	}

	_, err = w.Write(data)
	return err
}

// sendCommand sends a command to the browser extension and returns the response.
func (b *bridge) sendCommand(name string, params map[string]any) (any, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	msg := map[string]any{"name": name}
	for k, v := range params {
		msg[k] = v
	}

	if err := writeMessage(os.Stdout, msg); err != nil {
		return nil, fmt.Errorf("write: %w", err)
	}

	resp, err := readMessage(os.Stdin)
	if err != nil {
		return nil, fmt.Errorf("read: %w", err)
	}

	return resp["response"], nil
}
