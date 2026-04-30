package main

import (
	"alpha-signal/internal"
	"log/slog"
	"os"
)

func main() {
	if err := internal.NewApp().Run(); err != nil {
		slog.Error("application exited", "err", err)
		os.Exit(1)
	}
}
