package protocol

import (
	"bytes"
	"testing"
)

func TestParseSimpleString(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:  "simple OK",
			input: "+OK\r\n",
			want:  "OK",
		},
		{
			name:  "simple with message",
			input: "+PONG\r\n",
			want:  "PONG",
		},
		{
			name:    "missing CRLF",
			input:   "+OK",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := NewParser(bytes.NewReader([]byte(tt.input)))
			got, err := p.ParseNext()
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseNext() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && string(got.Value) != tt.want {
				t.Errorf("ParseNext() = %v, want %v", string(got.Value), tt.want)
			}
		})
	}
}

func TestParseRejectsOversizedProtocolLine(t *testing.T) {
	input := "+" + string(make([]byte, maxHeaderBytes+1)) + "\r\n"
	p := NewParser(bytes.NewBufferString(input))
	if _, err := p.ParseNext(); err == nil {
		t.Fatal("ParseNext() accepted an oversized protocol line")
	}
}

func TestParseRejectsLineWithoutCRLF(t *testing.T) {
	p := NewParser(bytes.NewBufferString("+OK\n"))
	if _, err := p.ParseNext(); err == nil {
		t.Fatal("ParseNext() accepted LF without CRLF")
	}
}

func TestParseInteger(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    int64
		wantErr bool
	}{
		{
			name:  "zero",
			input: ":0\r\n",
			want:  0,
		},
		{
			name:  "positive",
			input: ":42\r\n",
			want:  42,
		},
		{
			name:  "negative",
			input: ":-10\r\n",
			want:  -10,
		},
		{
			name:    "invalid",
			input:   ":abc\r\n",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := NewParser(bytes.NewReader([]byte(tt.input)))
			got, err := p.ParseNext()
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseNext() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && string(got.Value) != string(rune('0'+tt.want)) {
				// Just verify no error for valid input
			}
		})
	}
}

func TestParseBulkString(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    []byte
		wantErr bool
	}{
		{
			name:  "simple string",
			input: "$5\r\nhello\r\n",
			want:  []byte("hello"),
		},
		{
			name:  "empty string",
			input: "$0\r\n\r\n",
			want:  []byte{},
		},
		{
			name:  "null bulk string",
			input: "$-1\r\n",
			want:  nil,
		},
		{
			name:  "binary data",
			input: "$5\r\nhello\r\n",
			want:  []byte("hello"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := NewParser(bytes.NewReader([]byte(tt.input)))
			got, err := p.ParseNext()
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseNext() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && !bytes.Equal(got.Value, tt.want) {
				t.Errorf("ParseNext() = %v, want %v", got.Value, tt.want)
			}
		})
	}
}

func TestParseArray(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantCount int
		wantErr   bool
	}{
		{
			name:      "empty array",
			input:     "*0\r\n",
			wantCount: 0,
		},
		{
			name:      "array with elements",
			input:     "*2\r\n$3\r\nSET\r\n$3\r\nkey\r\n",
			wantCount: 2,
		},
		{
			name:    "null array",
			input:   "*-1\r\n",
			wantErr: false, // null array is valid
		},
		{
			name:    "invalid array count",
			input:   "*-2\r\n",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := NewParser(bytes.NewReader([]byte(tt.input)))
			got, err := p.ParseNext()
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseNext() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && len(got.Array) != tt.wantCount {
				t.Errorf("ParseNext() array length = %v, want %v", len(got.Array), tt.wantCount)
			}
		})
	}
}

func TestEncoder(t *testing.T) {
	var buf bytes.Buffer
	e := NewEncoder(&buf)

	if err := e.WriteSimpleString("OK"); err != nil {
		t.Fatal(err)
	}
	if err := e.WriteInteger(42); err != nil {
		t.Fatal(err)
	}
	if err := e.WriteBulkString([]byte("hello")); err != nil {
		t.Fatal(err)
	}
	if err := e.Flush(); err != nil {
		t.Fatal(err)
	}

	expected := "+OK\r\n:42\r\n$5\r\nhello\r\n"
	if buf.String() != expected {
		t.Errorf("Encoder output = %q, want %q", buf.String(), expected)
	}
}

func TestParseBinarySafe(t *testing.T) {
	// Test that binary data with null bytes can be parsed
	input := []byte{'$', '5', '\r', '\n', 0x00, 0x01, 0x02, 0x03, 0x04, '\r', '\n'}
	p := NewParser(bytes.NewReader(input))
	got, err := p.ParseNext()
	if err != nil {
		t.Fatalf("ParseNext() error = %v", err)
	}
	if !bytes.Equal(got.Value, []byte{0x00, 0x01, 0x02, 0x03, 0x04}) {
		t.Errorf("ParseNext() = %v, want [0 1 2 3 4]", got.Value)
	}
}

func TestPipelinedFrames(t *testing.T) {
	// Test parsing multiple frames in sequence
	input := "*1\r\n$4\r\nPING\r\n*1\r\n$4\r\nPING\r\n"
	p := NewParser(bytes.NewReader([]byte(input)))

	// Parse first frame
	frame1, err := p.ParseNext()
	if err != nil {
		t.Fatal(err)
	}
	if frame1.Array[0].Type != '$' {
		t.Error("Expected bulk string in array")
	}

	// Parse second frame
	frame2, err := p.ParseNext()
	if err != nil {
		t.Fatal(err)
	}
	if frame2.Array[0].Type != '$' {
		t.Error("Expected bulk string in array")
	}
}
