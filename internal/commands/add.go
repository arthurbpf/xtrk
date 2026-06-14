package commands

import (
	"time"

	"github.com/urfave/cli/v2"

	"xtrk/internal/models"
	"xtrk/internal/storage"
)

func Add(storage *storage.Storage) *cli.Command {
	return &cli.Command{
		Name:  "add",
		Usage: "Add a new expense",
		Flags: []cli.Flag{
			&cli.Float64Flag{Name: "amount", Required: true},
			&cli.StringFlag{Name: "description", Required: true},
			&cli.StringFlag{Name: "category", DefaultText: "uncategorized"},
			&cli.StringFlag{Name: "date", DefaultText: time.Now().Format("2006-01-02")},
			&cli.StringFlag{Name: "paid-by"},
			&cli.StringFlag{Name: "split-override"},
		},
		Action: func(c *cli.Context) error {
			data, err := storage.Load()
			if err != nil {
				return err
			}

			expense := models.Expense{
				ID:          models.GenerateID(),
				Amount:      c.Float64("amount"),
				Description: c.String("description"),
				Category:    c.String("category"),
				Date:        c.String("date"),
				PaidBy:      c.String("paid-by"),
				CustomSplit: false,
				CreatedAt:   time.Now(),
			}

			data.Expenses = append(data.Expenses, expense)
			return storage.Save(data)
		},
	}
}
