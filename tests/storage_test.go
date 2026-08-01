package tests

import (
	"os"
	"testing"

	"xtrk/internal/models"
	"xtrk/internal/storage"
)

func TestStorageLoadSave(t *testing.T) {
	tmp := "/tmp/test_expenses.json"
	s := storage.New(tmp)
	defer os.Remove(tmp)

	data := &models.ExpensesFile{
		Config: models.Config{
			Currency:     "EUR",
			People:       []string{"arthur", "girlfriend"},
			DefaultSplit: map[string]float64{"arthur": 0.65, "girlfriend": 0.35},
		},
		Expenses: []models.Expense{},
	}

	if err := s.Save(data); err != nil {
		t.Fatal(err)
	}

	loaded, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}

	if loaded.Config.Currency != "EUR" {
		t.Errorf("expected EUR, got %s", loaded.Config.Currency)
	}
	if len(loaded.Config.People) != 2 {
		t.Errorf("expected 2 people, got %d", len(loaded.Config.People))
	}
}

func TestStorageAddExpense(t *testing.T) {
	tmp := "/tmp/test_expenses2.json"
	s := storage.New(tmp)
	defer os.Remove(tmp)

	data := &models.ExpensesFile{
		Config: models.Config{
			Currency:     "EUR",
			People:       []string{"arthur", "girlfriend"},
			DefaultSplit: map[string]float64{"arthur": 0.65, "girlfriend": 0.35},
		},
		Expenses: []models.Expense{},
	}
	if err := s.Save(data); err != nil {
		t.Fatal(err)
	}

	data.Expenses = append(data.Expenses, models.Expense{
		ID:       "test123",
		Amount:   50.00,
		Category: "food",
		Date:     "2026-06-14",
	})
	if err := s.Save(data); err != nil {
		t.Fatal(err)
	}

	loaded, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Expenses) != 1 {
		t.Errorf("expected 1 expense, got %d", len(loaded.Expenses))
	}
}
