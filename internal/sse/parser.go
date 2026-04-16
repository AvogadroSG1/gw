// Package sse provides a parser for Server-Sent Events (SSE) streams.
package sse

import (
	"bufio"
	"io"
	"strings"
)

// DefaultInitialBuf is the initial buffer size for the scanner (1 MB).
const DefaultInitialBuf = 1 << 20

// DefaultMaxBuf is the maximum buffer size for the scanner (64 MB).
const DefaultMaxBuf = 64 << 20

// Event represents a single Server-Sent Event.
type Event struct {
	Type string // The event type (from "event:" line). Empty if not specified.
	Data string // The event data (from "data:" lines, joined with newlines).
}

// Parse reads all SSE events from the reader using default buffer sizes.
func Parse(r io.Reader) ([]Event, error) {
	return ParseWithBuffer(r, DefaultInitialBuf, DefaultMaxBuf)
}

// ParseWithBuffer reads all SSE events from the reader with configurable
// initial and maximum buffer sizes for the underlying scanner.
func ParseWithBuffer(r io.Reader, initialBuf, maxBuf int) ([]Event, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, initialBuf), maxBuf)

	var events []Event
	var currentType string
	var dataLines []string

	for scanner.Scan() {
		line := scanner.Text()

		switch {
		case line == "":
			// Empty line marks end of an event.
			if len(dataLines) > 0 {
				events = append(events, Event{
					Type: currentType,
					Data: strings.Join(dataLines, "\n"),
				})
			}
			currentType = ""
			dataLines = nil

		case strings.HasPrefix(line, "event: "):
			currentType = strings.TrimPrefix(line, "event: ")

		case strings.HasPrefix(line, "data: "):
			dataLines = append(dataLines, strings.TrimPrefix(line, "data: "))

		case strings.HasPrefix(line, ":"):
			// Comment line — ignore.

		default:
			// Unknown field — ignore per SSE spec.
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	// Handle trailing event without final empty line.
	if len(dataLines) > 0 {
		events = append(events, Event{
			Type: currentType,
			Data: strings.Join(dataLines, "\n"),
		})
	}

	return events, nil
}
