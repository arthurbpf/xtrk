package commands

import (
	"time"

	"github.com/spf13/cobra"

	"xtrk/internal/models"
	"xtrk/internal/storage"
)

func AddCmd(s *storage.Storage) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "add",
		Short: "Add a new expense",
		RunE: func(cmd *cobra.Command, args []string) error {
			amount, _ := cmd.Flags().GetFloat64("amount")
			description, _ := cmd.Flags().GetString("description")
			category, _ := cmd.Flags().GetString("category")
			date, _ := cmd.Flags().GetString("date")
			paidBy, _ := cmd.Flags().GetString("paid-by")
			splitOverride, _ := cmd.Flags().GetString("split-override")
			_ = splitOverride

			data, err := s.Load()
			if err != nil {
				return err
			}

			expense := models.Expense{
				ID:          models.GenerateID(),
				Amount:      amount,
				Description: description,
				Category:    category,
				Date:        date,
				PaidBy:      paidBy,
				CustomSplit: false,
				CreatedAt:   time.Now(),
			}

			data.Expenses = append(data.Expenses, expense)
			return s.Save(data)
		},
	}

	cmd.Flags().Float64("amount", 0, "Expense amount")
	cmd.MarkFlagRequired("amount")
	cmd.Flags().String("description", "", "Expense description")
	cmd.MarkFlagRequired("description")
	cmd.Flags().String("category", "uncategorized", "Expense category")
	cmd.Flags().String("date", time.Now().Format("2006-01-02"), "Expense date")
	cmd.Flags().String("paid-by", "", "Who paid")
	cmd.Flags().String("split-override", "", "Split override (JSON)")

	return cmd
}
