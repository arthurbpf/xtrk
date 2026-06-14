package commands

import (
	"fmt"
	"sort"

	"github.com/spf13/cobra"

	"xtrk/internal/models"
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

			// Filter expenses
			var filtered []models.Expense
			for _, exp := range data.Expenses {
				if category != "" && exp.Category != category {
					continue
				}
				if month != "" && len(exp.Date) >= 7 && exp.Date[:7] != month {
					continue
				}
				filtered = append(filtered, exp)
			}

			// Sort by date descending (newest first)
			sort.Slice(filtered, func(i, j int) bool {
				return filtered[i].Date > filtered[j].Date
			})

			out := cmd.OutOrStdout()
			if len(filtered) == 0 {
				fmt.Fprintln(out, "No expenses found.")
				return nil
			}

			for _, exp := range filtered {
				fmt.Fprintf(out, "%s | %s | %.2f | %s | %s\n",
					exp.Date, exp.Category, exp.Amount, exp.Description, exp.PaidBy)
			}
			return nil
		},
	}

	cmd.Flags().String("category", "", "Filter by category")
	cmd.Flags().String("month", "", "Filter by month (YYYY-MM)")

	return cmd
}
