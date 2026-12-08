package main

import (
	"context"
	"os"

	"github.com/ampersoftware/sptest/internal/cli"
)

var Version = ""

func main() {
	if err := cli.NewApplication(Version).Call(context.Background(), os.Args[1:]...); err != nil {
		os.Exit(1)
	}
}
