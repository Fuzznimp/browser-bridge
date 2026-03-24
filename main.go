package main

import (
	"fmt"
	"os"
)

func main() {
	b := &bridge{}

	if err := startServer(b); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
