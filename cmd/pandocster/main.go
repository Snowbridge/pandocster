package main

import (
	"os"

	"github.com/Snowbridge/pandocster/internal/bootstrap"
)

func main() {
	os.Exit(bootstrap.Run(os.Args[1:], os.Stdout, os.Stderr))
}
