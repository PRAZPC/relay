package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"os"
	"strings"

	"github.com/relayproj/relay/internal/protocol"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: relay-cli <host:port> [command...]")
		fmt.Println("   or: relay-cli --interactive <host:port>")
		os.Exit(1)
	}

	address := os.Args[1]
	if address == "--interactive" || address == "-i" {
		runInteractive()
		return
	}

	connectAndRun(address, os.Args[2:])
}

func connectAndRun(address string, args []string) {
	conn, err := net.Dial("tcp", address)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Connection failed: %v\n", err)
		os.Exit(1)
	}
	defer conn.Close()

	// Send command
	cmd := buildCommand(args)
	encoder := protocol.NewEncoder(conn)
	if err := encoder.WriteArray(cmd); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to send command: %v\n", err)
		os.Exit(1)
	}
	if err := encoder.Flush(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to flush: %v\n", err)
		os.Exit(1)
	}

	// Read response
	parser := protocol.NewParser(conn)
	resp, err := parser.ParseNext()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to read response: %v\n", err)
		os.Exit(1)
	}

	printResponse(resp)
}

func runInteractive() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: relay-cli --interactive <host:port>")
		os.Exit(1)
	}

	address := os.Args[2]
	conn, err := net.Dial("tcp", address)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Connection failed: %v\n", err)
		os.Exit(1)
	}
	defer conn.Close()

	fmt.Printf("Connected to %s\n", address)
	fmt.Println("Type commands or 'quit' to exit")

	encoder := protocol.NewEncoder(conn)
	parser := protocol.NewParser(conn)
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}

		line := scanner.Text()
		if line == "quit" || line == "exit" || line == "bye" {
			fmt.Println("Goodbye")
			return
		}

		args := strings.Fields(line)
		if len(args) == 0 {
			continue
		}

		cmd := buildCommand(args)
		if err := encoder.WriteArray(cmd); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to send: %v\n", err)
			continue
		}
		if err := encoder.Flush(); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to flush: %v\n", err)
			continue
		}

		resp, err := parser.ParseNext()
		if err != nil {
			if err == io.EOF {
				fmt.Println("Connection closed by server")
				return
			}
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			continue
		}

		printResponse(resp)
	}
}

func buildCommand(args []string) []protocol.Frame {
	frames := make([]protocol.Frame, len(args))
	for i, arg := range args {
		if i == 0 {
			arg = strings.ToUpper(arg)
		}
		frames[i] = protocol.Frame{
			Type:  '$',
			Value: []byte(arg),
		}
	}
	return frames
}

func printResponse(resp protocol.Frame) {
	switch resp.Type {
	case '+':
		fmt.Println(string(resp.Value))
	case '-':
		fmt.Fprintf(os.Stderr, "(error) %s\n", string(resp.Value))
	case ':':
		fmt.Println(string(resp.Value))
	case '$':
		if resp.Value == nil {
			fmt.Println("(nil)")
		} else {
			fmt.Println(string(resp.Value))
		}
	case '*':
		if resp.Array == nil {
			fmt.Println("(nil)")
		} else if len(resp.Array) == 0 {
			fmt.Println("[]")
		} else {
			for i, f := range resp.Array {
				if i > 0 {
					fmt.Print(")")
				}
				printResponse(f)
			}
		}
	default:
		fmt.Printf("Unknown type: %c\n", resp.Type)
	}
}
