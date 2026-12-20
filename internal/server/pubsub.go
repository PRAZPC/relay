package server

import (
	"io"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/PRAZPC/relay/internal/protocol"
	"github.com/PRAZPC/relay/internal/pubsub"
)

func subscriptionCommand(command string) bool {
	switch command {
	case "SUBSCRIBE", "PSUBSCRIBE", "UNSUBSCRIBE", "PUNSUBSCRIBE":
		return true
	default:
		return false
	}
}

func (s *Server) pubSubCommand(subscriber *pubsub.Subscriber, args []string) []protocol.Frame {
	command := args[0]
	if command == "PUBLISH" {
		if len(args) != 3 {
			return []protocol.Frame{errorFrame("ERR wrong number of arguments for 'PUBLISH' command")}
		}
		if len(args[1]) > pubsub.MaxNameBytes {
			return []protocol.Frame{errorFrame("ERR channel name exceeds 1024 bytes")}
		}
		return []protocol.Frame{pubSubCount(s.hub.Publish(args[1], args[2]))}
	}
	patterns := command == "PSUBSCRIBE" || command == "PUNSUBSCRIBE"
	adding := command == "SUBSCRIBE" || command == "PSUBSCRIBE"
	if adding && len(args) == 1 {
		return []protocol.Frame{errorFrame("ERR wrong number of arguments for '" + command + "' command")}
	}
	var acks []pubsub.Ack
	if adding {
		var err error
		acks, err = s.hub.Subscribe(subscriber, args[1:], patterns)
		if err != nil {
			return []protocol.Frame{errorFrame("ERR " + err.Error())}
		}
	} else {
		acks = s.hub.Unsubscribe(subscriber, args[1:], patterns)
	}
	frames := make([]protocol.Frame, 0, len(acks))
	kind := pubSubBulk(strings.ToLower(command))
	for _, ack := range acks {
		name := pubSubBulk(ack.Name)
		if ack.Null {
			name.Value = nil
		}
		frames = append(frames, protocol.Frame{Type: '*', Array: []protocol.Frame{kind, name, pubSubCount(ack.Count)}})
	}
	return frames
}

func (s *Server) readClientRequest(conn net.Conn, parser *protocol.Parser, encoder *protocol.Encoder, subscriber *pubsub.Subscriber, subscribed bool) (protocol.Frame, error) {
	if !subscribed {
		return parser.ParseNext()
	}
	type parseResult struct {
		frame protocol.Frame
		err   error
	}
	// The command loop owns the encoder while the parser waits for input.
	result := make(chan parseResult, 1)
	go func() {
		frame, err := parser.ParseNext()
		result <- parseResult{frame: frame, err: err}
	}()
	for {
		select {
		case request := <-result:
			return request.frame, request.err
		case message := <-subscriber.Messages():
			if !s.hub.Consume(subscriber, message) {
				continue
			}
			frame := messageFrame(message)
			if err := sendClientFrames(conn, encoder, frame); err != nil {
				_ = conn.Close()
				<-result
				return protocol.Frame{}, io.EOF
			}
		}
	}
}

func messageFrame(message pubsub.Message) protocol.Frame {
	channel, content := pubSubBulk(message.Channel), pubSubBulk(message.Content)
	if pattern, ok := message.Pattern(); ok {
		return protocol.Frame{Type: '*', Array: []protocol.Frame{pubSubBulk("pmessage"), pubSubBulk(pattern), channel, content}}
	}
	return protocol.Frame{Type: '*', Array: []protocol.Frame{pubSubBulk("message"), channel, content}}
}

func pubSubBulk(value string) protocol.Frame {
	return protocol.Frame{Type: '$', Value: []byte(value)}
}

func pubSubCount(count int) protocol.Frame {
	return protocol.Frame{Type: ':', Value: []byte(strconv.Itoa(count))}
}

func sendClientFrames(conn net.Conn, encoder *protocol.Encoder, frames ...protocol.Frame) error {
	if err := conn.SetWriteDeadline(time.Now().Add(writeTimeout)); err != nil {
		return err
	}
	for _, frame := range frames {
		if err := writeFrame(encoder, frame); err != nil {
			return err
		}
	}
	return encoder.Flush()
}
