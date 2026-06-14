package commands

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"xtrk/internal/storage"
)

func SummaryCmd(storage *storage.Storage) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "summary",
		Short: "Show monthly summary by category",
		RunE: func(cmd *cobra.Command, args []string) error {
			data, err := storage.Load()
			if err != nil {
				return err
			}

			month, _ := cmd.Flags().GetString("month")
			if month == "" {
				month = time.Now().Format("2006-01")
			}

			totals := make(map[string]float64)
			for _, exp := range data.Expenses {
				if strings.HasPrefix(exp.Date, month) {
					totals[exp.Category] += exp.Amount
				}
			}

			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "Summary for %s:\n", month)

			if len(totals) == 0 {
				fmt.Fprintln(out, "  No expenses found for this month.")
				return nil
			}

			// Sort categories for deterministic output
			var categories []string
			for cat := range totals {
				categories = append(categories, cat)
			}
			sort.Strings(categories)

			var total float64
			for _, cat := range categories {
				amt := totals[cat]
				fmt.Fprintf(out, "  %s: %.2f\n", cat, amt)
				total += amt
			}
			fmt.Fprintf(out, "  Total: %.2f\n", total)
			return nil
		},
	}

	cmd.Flags().String("month", "", "Month to summarize (YYYY-MM)")

	return cmd
}
