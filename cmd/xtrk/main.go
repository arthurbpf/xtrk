package main

import (
	"os"

	"github.com/spf13/cobra"

	"xtrk/internal/commands"
	"xtrk/internal/storage"
)

func main() {
	storage := storage.New("expenses.json")

	rootCmd := &cobra.Command{
		Use:   "xtrk",
		Short: "Expense tracker for couples",
	}

	rootCmd.AddCommand(commands.AddCmd(storage))
	rootCmd.AddCommand(commands.ListCmd(storage))
	rootCmd.AddCommand(commands.SummaryCmd(storage))
	rootCmd.AddCommand(commands.BalanceCmd(storage))
	rootCmd.AddCommand(commands.ConfigCmd(storage))
	rootCmd.AddCommand(commands.CompletionCmd())

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
