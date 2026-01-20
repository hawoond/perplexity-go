package sse

import (
	"bufio"
	"bytes"
	"io"
	"strings"
)

type Event struct {
	Type string
	Data string
	ID   string
}

type Reader struct {
	scanner *bufio.Scanner
}

func NewReader(r io.Reader) *Reader {
	scanner := bufio.NewScanner(r)
	scanner.Split(scanEvents)
	return &Reader{scanner: scanner}
}

func (r *Reader) Next() (*Event, error) {
	if !r.scanner.Scan() {
		if err := r.scanner.Err(); err != nil {
			return nil, err
		}
		return nil, io.EOF
	}
	
	return parseEvent(r.scanner.Bytes()), nil
}

func scanEvents(data []byte, atEOF bool) (advance int, token []byte, err error) {
	if atEOF && len(data) == 0 {
		return 0, nil, nil
	}
	
	separator := []byte("\n\n")
	if i := bytes.Index(data, separator); i >= 0 {
		return i + len(separator), data[0:i], nil
	}
	
	if atEOF {
		return len(data), data, nil
	}
	
	return 0, nil, nil
}

func parseEvent(data []byte) *Event {
	event := &Event{}
	lines := bytes.Split(data, []byte("\n"))
	
	for _, line := range lines {
		if len(line) == 0 {
			continue
		}
		
		if line[0] == ':' {
			continue
		}
		
		parts := bytes.SplitN(line, []byte(":"), 2)
		if len(parts) != 2 {
			continue
		}
		
		field := string(parts[0])
		value := string(bytes.TrimPrefix(parts[1], []byte(" ")))
		
		switch field {
		case "event":
			event.Type = value
		case "data":
			if event.Data != "" {
				event.Data += "\n"
			}
			event.Data += value
		case "id":
			event.ID = value
		}
	}
	
	return event
}

func (e *Event) IsData() bool {
	return strings.TrimSpace(e.Data) != ""
}

func (e *Event) IsDone() bool {
	return e.Data == "[DONE]"
}
