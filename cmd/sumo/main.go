// sumo: stub. Nothing deploys yet. See docs/recommendation.md.
package main

import (
	"fmt"
	"os"
)

const version = "0.0.1"

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: sumo <version|up>")
		os.Exit(2)
	}
	switch os.Args[1] {
	case "version":
		fmt.Println("sumo", version)
	case "up":
		fmt.Fprintln(os.Stderr, "sumo up: not implemented yet. See docs/recommendation.md.")
		os.Exit(1)
	default:
		fmt.Fprintln(os.Stderr, "unknown command:", os.Args[1])
		os.Exit(2)
	}
}
