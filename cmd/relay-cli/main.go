package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/PRAZPC/relay/internal/protocol"
	"github.com/PRAZPC/relay/pkg/relayclient"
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
	client, err := dial(address)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Connection failed: %v\n", err)
		os.Exit(1)
	}
	defer client.Close()
	resp, err := runCommand(client, args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "(error) %v\n", err)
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
	client, err := dial(address)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Connection failed: %v\n", err)
		os.Exit(1)
	}
	defer client.Close()

	fmt.Printf("Connected to %s\n", address)
	fmt.Println("Type commands or 'quit' to exit")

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

		resp, err := runCommand(client, args)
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

func dial(address string) (*relayclient.Client, error) {
	options := relayclient.Options{Password: os.Getenv("RELAY_PASSWORD")}
	if os.Getenv("RELAY_TLS") == "true" || os.Getenv("RELAY_TLS_CA_FILE") != "" {
		tlsConfig, err := relayclient.TLSWithCA(os.Getenv("RELAY_TLS_CA_FILE"))
		if err != nil {
			return nil, err
		}
		options.TLSConfig = tlsConfig
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return relayclient.Dial(ctx, address, options)
}

func runCommand(client *relayclient.Client, args []string) (relayclient.Reply, error) {
	if len(args) == 0 {
		return relayclient.Reply{}, fmt.Errorf("a Relay command is required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return client.Do(ctx, strings.ToUpper(args[0]), args[1:]...)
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
