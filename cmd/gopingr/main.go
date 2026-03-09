package main

import (
	"context"
	"fmt"
	"os"
)

func main() {
	app, cleanup, err := initAppFromFlags()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to initialize app: %v\n", err)
		os.Exit(1)
	}

	defer func() {
		if cleanup != nil {
			_ = cleanup()
		}
	}()

	if err := app.Run(context.Background()); err != nil {
		fmt.Fprintf(os.Stderr, "application error: %v\n", err)
		os.Exit(1)
	}
}
