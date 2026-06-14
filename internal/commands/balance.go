package commands

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"xtrk/internal/storage"
)

func BalanceCmd(storage *storage.Storage) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "balance",
		Short: "Calculate who owes whom",
		RunE: func(cmd *cobra.Command, args []string) error {
			data, err := storage.Load()
			if err != nil {
				return err
			}

			month, _ := cmd.Flags().GetString("month")
			if month == "" {
				month = time.Now().Format("2006-01")
			}

			balances := make(map[string]float64)
			for _, person := range data.Config.People {
				balances[person] = 0
			}

			for _, exp := range data.Expenses {
				if !strings.HasPrefix(exp.Date, month) {
					continue
				}
				split := exp.Split
				if !exp.CustomSplit {
					split = data.Config.DefaultSplit
				}
				for person, ratio := range split {
					balances[person] -= exp.Amount * ratio
				}
				balances[exp.PaidBy] += exp.Amount
			}

			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "Balance for %s:\n", month)

			// Sort people for deterministic output
			var people []string
			for person := range balances {
				people = append(people, person)
			}
			sort.Strings(people)

			for _, person := range people {
				fmt.Fprintf(out, "  %s: %.2f\n", person, balances[person])
			}
			return nil
		},
	}

	cmd.Flags().String("month", "", "Month to calculate balance (YYYY-MM)")

	return cmd
}
