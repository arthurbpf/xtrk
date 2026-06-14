package commands

import (
	"fmt"

	"github.com/spf13/cobra"

	"xtrk/internal/storage"
)

func ListCmd(storage *storage.Storage) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List expenses",
		RunE: func(cmd *cobra.Command, args []string) error {
			data, err := storage.Load()
			if err != nil {
				return err
			}

			category, _ := cmd.Flags().GetString("category")
			month, _ := cmd.Flags().GetString("month")

			for _, exp := range data.Expenses {
				if category != "" && exp.Category != category {
					continue
				}
				if month != "" && len(exp.Date) >= 7 && exp.Date[:7] != month {
					continue
				}
				fmt.Printf("%s | %s | %.2f | %s | %s\n",
					exp.Date, exp.Category, exp.Amount, exp.Description, exp.PaidBy)
			}
			return nil
		},
	}

	cmd.Flags().String("category", "", "Filter by category")
	cmd.Flags().String("month", "", "Filter by month (YYYY-MM)")

	return cmd
}
