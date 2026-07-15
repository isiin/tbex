package main

import (
	"context"
	"os"
	"os/signal"

	cmd "github.com/isiin/tbex/internal/cli"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	cmd.Execute(ctx)
}
