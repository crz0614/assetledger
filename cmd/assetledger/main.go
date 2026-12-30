package main

import (
	"os"

	"github.com/crz0614/assetledger/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
