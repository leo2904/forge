package main

import (
	"context"
	"fmt"
	"os"

	"github.com/leo2904/forge/application/bootstrap"
)

func main() {
	app := bootstrap.New(os.Stdout, os.Stderr)
	if err := app.Run(context.Background(), os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
