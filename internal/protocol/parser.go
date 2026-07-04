// Package protocol implements a RESP-inspired binary-safe TCP protocol parser.
package protocol

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
)

// Limits for protocol parsing.
const (
	MaxFrameBytes       = 16 * 1024 * 1024 // 16 MiB
	MaxBulkBytes        = 8 * 1024 * 1024  // 8 MiB
	MaxArguments        = 1024
	MaxPipelineInflight = 256
)

// ParseError represents a protocol parsing error.
type ParseError struct {
	Msg string
}

func (e *ParseError) Error() string { return e.Msg }

// Frame represents a parsed RESP frame.
type Frame struct {
	Type  byte
	Value []byte
	Array []Frame
}

// Parser handles incremental frame parsing from a TCP connection.
type Parser struct {
	reader *bufio.Reader
}

// NewParser creates a new protocol parser.
func NewParser(r io.Reader) *Parser {
	return &Parser{
		reader: bufio.NewReader(r),
	}
}

// ParseNext parses the next frame from the reader.
// Returns io.EOF if the connection is closed.
// Returns an error for malformed frames.
func (p *Parser) ParseNext() (Frame, error) {
	// Read the first byte to determine frame type
	firstByte, err := p.reader.ReadByte()
	if err != nil {
		return Frame{}, err
	}

	switch firstByte {
	case '+':
		return p.parseSimpleString()
	case '-':
		return p.parseError()
	case ':':
		return p.parseInteger()
	case '$':
		return p.parseBulkString()
	case '*':
		return p.parseArray()
	default:
		return Frame{}, &ParseError{Msg: fmt.Sprintf("invalid frame type: %c", firstByte)}
	}
}

func (p *Parser) parseSimpleString() (Frame, error) {
	line, err := p.reader.ReadString('\n')
	if err != nil {
		return Frame{}, err
	}
	// Remove trailing CRLF
	if len(line) >= 2 && line[len(line)-2] == '\r' {
		line = line[:len(line)-2]
	}
	return Frame{Type: '+', Value: []byte(line)}, nil
}

func (p *Parser) parseError() (Frame, error) {
	line, err := p.reader.ReadString('\n')
	if err != nil {
		return Frame{}, err
	}
	// Remove leading '-' and trailing CRLF
	if len(line) >= 2 && line[len(line)-2] == '\r' {
		line = line[:len(line)-2]
	}
	if len(line) > 0 && line[0] == '-' {
		line = line[1:]
	}
	return Frame{Type: '-', Value: []byte(line)}, nil
}

func (p *Parser) parseInteger() (Frame, error) {
	line, err := p.reader.ReadString('\n')
	if err != nil {
		return Frame{}, err
	}
	// Remove trailing CRLF
	if len(line) >= 2 && line[len(line)-2] == '\r' {
		line = line[:len(line)-2]
	}
	// Remove leading ':'
	if len(line) > 0 && line[0] == ':' {
		line = line[1:]
	}
	val, err := strconv.ParseInt(line, 10, 64)
	if err != nil {
		return Frame{}, &ParseError{Msg: "invalid integer"}
	}
	return Frame{Type: ':', Value: []byte(line)}, nil
}

func (p *Parser) parseBulkString() (Frame, error) {
	line, err := p.reader.ReadString('\n')
	if err != nil {
		return Frame{}, err
	}
	// Remove trailing CRLF
	if len(line) >= 2 && line[len(line)-2] == '\r' {
		line = line[:len(line)-2]
	}
	// Remove leading '$'
	if len(line) > 0 && line[0] == '$' {
		line = line[1:]
	}

	length, err := strconv.Atoi(line)
	if err != nil {
		return Frame{}, &ParseError{Msg: "invalid bulk string length"}
	}

	// Handle null bulk string
	if length == -1 {
		return Frame{Type: '$', Value: nil}, nil
	}

	if length < 0 || length > MaxBulkBytes {
		return Frame{}, &ParseError{Msg: "bulk string length out of range"}
	}

	// Read exactly length bytes
	buf := make([]byte, length)
	_, err = io.ReadFull(p.reader, buf)
	if err != nil {
		return Frame{}, fmt.Errorf("reading bulk string: %w", err)
	}

	// Read trailing CRLF
	crlf, err := p.reader.ReadString('\n')
	if err != nil {
		return Frame{}, err
	}
	if len(crlf) < 2 || crlf[len(crlf)-1] != '\n' || (len(crlf) >= 2 && crlf[len(crlf)-2] != '\r') {
		return Frame{}, &ParseError{Msg: "missing CRLF after bulk string"}
	}

	return Frame{Type: '$', Value: buf}, nil
}

func (p *Parser) parseArray() (Frame, error) {
	line, err := p.reader.ReadString('\n')
	if err != nil {
		return Frame{}, err
	}
	// Remove trailing CRLF
	if len(line) >= 2 && line[len(line)-2] == '\r' {
		line = line[:len(line)-2]
	}
	// Remove leading '*'
	if len(line) > 0 && line[0] == '*' {
		line = line[1:]
	}

	count, err := strconv.Atoi(line)
	if err != nil {
		return Frame{}, &ParseError{Msg: "invalid array length"}
	}

	// Handle null array
	if count == -1 {
		return Frame{Type: '*', Value: nil}, nil
	}

	if count < 0 || count > MaxArguments {
		return Frame{}, &ParseError{Msg: "array length out of range"}
	}

	array := make([]Frame, count)
	for i := 0; i < count; i++ {
		array[i], err = p.ParseNext()
		if err != nil {
			return Frame{}, err
		}
	}

	return Frame{Type: '*', Array: array}, nil
}

// Encoder handles frame encoding for responses.
type Encoder struct {
	writer *bufio.Writer
}

// NewEncoder creates a new frame encoder.
func NewEncoder(w io.Writer) *Encoder {
	return &Encoder{writer: bufio.NewWriter(w)}
}

// WriteSimpleString writes a simple string response.
func (e *Encoder) WriteSimpleString(s string) error {
	_, err := fmt.Fprintf(e.writer, "+%s\r\n", s)
	return err
}

// WriteError writes an error response.
func (e *Encoder) WriteError(s string) error {
	_, err := fmt.Fprintf(e.writer, "-%s\r\n", s)
	return err
}

// WriteInteger writes an integer response.
func (e *Encoder) WriteInteger(n int64) error {
	_, err := fmt.Fprintf(e.writer, ":%d\r\n", n)
	return err
}

// WriteBulkString writes a bulk string response.
func (e *Encoder) WriteBulkString(data []byte) error {
	if data == nil {
		_, err := e.writer.WriteString("$-1\r\n")
		return err
	}
	_, err := fmt.Fprintf(e.writer, "$%d\r\n", len(data))
	if err != nil {
		return err
	}
	_, err = e.writer.Write(data)
	if err != nil {
		return err
	}
	_, err = e.writer.WriteString("\r\n")
	return err
}

// WriteArray writes an array response.
func (e *Encoder) WriteArray(frames []Frame) error {
	if frames == nil {
		_, err := e.writer.WriteString("*-1\r\n")
		return err
	}
	_, err := fmt.Fprintf(e.writer, "*%d\r\n", len(frames))
	if err != nil {
		return err
	}
	for _, f := range frames {
		if err := e.writeFrame(f); err != nil {
			return err
		}
	}
	return nil
}

func (e *Encoder) writeFrame(f Frame) error {
	switch f.Type {
	case '+':
		return e.WriteSimpleString(string(f.Value))
	case '-':
		return e.WriteError(string(f.Value))
	case ':':
		var n int64
		fmt.Sscanf(string(f.Value), "%d", &n)
		return e.WriteInteger(n)
	case '$':
		return e.WriteBulkString(f.Value)
	case '*':
		if f.Array == nil {
			_, err := e.writer.WriteString("*-1\r\n")
			return err
		}
		return e.WriteArray(f.Array)
	default:
		return errors.New("unknown frame type")
	}
}

// Flush flushes any pending data.
func (e *Encoder) Flush() error {
	return e.writer.Flush()
}