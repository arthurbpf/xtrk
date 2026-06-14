package storage

import (
	"encoding/json"
	"os"

	"xtrk/internal/models"
)

type Storage struct {
	FilePath string
}

func New(filePath string) *Storage {
	return &Storage{FilePath: filePath}
}

func (s *Storage) Load() (*models.ExpensesFile, error) {
	data, err := os.ReadFile(s.FilePath)
	if err != nil {
		return nil, err
	}
	var expenses models.ExpensesFile
	if err := json.Unmarshal(data, &expenses); err != nil {
		return nil, err
	}
	return &expenses, nil
}

func (s *Storage) Save(expenses *models.ExpensesFile) error {
	data, err := json.MarshalIndent(expenses, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.FilePath, data, 0644)
}
