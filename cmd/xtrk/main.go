package main

import (
	"os"

	"github.com/urfave/cli/v2"
)

func main() {
	app := &cli.App{
		Name:  "xtrk",
		Usage: "Expense tracker for couples",
	}

	app.Run(os.Args)
}
