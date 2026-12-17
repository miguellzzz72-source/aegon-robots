// main provides a CLI tool for viewing `.ftdc` files emitted by the `aegon-server`.
package main

import (
	"os"

	"go.aegonrobots.com/rdk/ftdc/parser"
)

func main() {
	if len(os.Args) < 2 {
		parser.NolintPrintln("Expected an FTDC filename. E.g: go run parser.go <path-to>/aegon-server.ftdc")
		return
	}

	parser.LaunchREPL(os.Args[1])
}
