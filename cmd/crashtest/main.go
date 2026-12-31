// Command crashtest checks whether a command is safe to run again after it
// dies halfway.
package main

import (
	"fmt"
	"io"
	"os"
)

// Exit codes. Code 1 is reserved for "a problem was found".
const (
	exitOK         = 0
	exitCannotTest = 2
)

const usage = `Usage: crashtest <command>

Commands:
  help    Show this message

Testing a command is not implemented yet.
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return exitCannotTest
	}
	switch args[0] {
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usage)
		return exitOK
	default:
		fmt.Fprintf(stderr, "crashtest: unknown command %q\n\n%s", args[0], usage)
		return exitCannotTest
	}
}
