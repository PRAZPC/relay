// relay-migrate moves a hash slot between offline Relay AOFs.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/PRAZPC/relay/internal/cluster"
	"github.com/PRAZPC/relay/internal/engine"
)

func main() {
	source := flag.String("source", "", "path to the source node's relay.aof")
	destination := flag.String("destination", "", "path to the destination node's relay.aof")
	slot := flag.Int("slot", -1, "hash slot to move (0–16383)")
	flag.Parse()
	if *source == "" || *destination == "" || *slot < 0 || *slot >= cluster.NumSlots || flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	moved, err := engine.MigrateSlot(*source, *destination, uint16(*slot))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Migration stopped after moving %d keys from slot %d. Keep both nodes stopped. %v\n", moved, *slot, err)
		os.Exit(1)
	}
	fmt.Printf("Moved %d keys from slot %d. Update cluster_slot_owners on all nodes before restarting.\n", moved, *slot)
}
