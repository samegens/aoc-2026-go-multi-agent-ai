// Command solve runs an Advent of Code 2026 day's solvers on an input file.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
)

const usage = "usage: solve <day> <input-file>"

func main() {
	os.Exit(runMain())
}

func runMain() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	a := app{days: days(), readFile: os.ReadFile}
	err := a.run(ctx, os.Args[1:], os.Stdout)
	if err != nil {
		reportError(err)
		return 1
	}
	return 0
}

func reportError(err error) {
	fmt.Fprintf(os.Stderr, "solve: %v\n", err)
	if errors.Is(err, errUsage) {
		fmt.Fprintln(os.Stderr, usage)
	}
}
