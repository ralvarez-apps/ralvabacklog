// Command rdk is a deprecated compatibility shim for rbg.
package main

import (
	"os"

	"go.ralva.dev/ralvabacklog/internal/cli"
)

func main() {
	os.Exit(cli.RunShim(os.Args[1:], os.Stdout, os.Stderr))
}
