package main

import (
	"os"

	"github.com/urfave/cli/v2"

	"xtrk/internal/commands"
	"xtrk/internal/storage"
)

func main() {
	storage := storage.New("expenses.json")
	app := &cli.App{
		Name:  "xtrk",
		Usage: "Expense tracker for couples",
		Commands: []*cli.Command{
			commands.Add(storage),
		},
	}
	if err := app.Run(os.Args); err != nil {
		os.Exit(1)
	}
}
