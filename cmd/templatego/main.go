package main

import (
	"os"

	"github.com/Ogekuri/GitHub-Template-Go/src/cli"
)

// @brief Forward command arguments and exit with the shared dispatcher status.
// @satisfies DES-003 REQ-048
func main() { os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr)) }
