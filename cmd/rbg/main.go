// Command rbg is the backlog CLI. It is a thin layer over internal/cli and backlog.
package main

import (
	"os"

	"go.ralva.dev/ralvabacklog/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
