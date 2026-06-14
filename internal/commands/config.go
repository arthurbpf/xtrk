package commands

import (
	"fmt"

	"github.com/spf13/cobra"

	"xtrk/internal/storage"
)

func ConfigCmd(storage *storage.Storage) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "View configuration",
		RunE: func(cmd *cobra.Command, args []string) error {
			data, err := storage.Load()
			if err != nil {
				return err
			}

			out := cmd.OutOrStdout()
			fmt.Fprintln(out, "Configuration:")
			fmt.Fprintf(out, "  Currency: %s\n", data.Config.Currency)
			fmt.Fprintf(out, "  People: %v\n", data.Config.People)
			fmt.Fprintf(out, "  Default Split: %v\n", data.Config.DefaultSplit)
			return nil
		},
	}

	return cmd
}
