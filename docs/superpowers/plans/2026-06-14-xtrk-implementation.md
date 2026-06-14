# xtrk Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a working xtrk CLI for tracking shared expenses with configurable splits and monthly summaries.

**Architecture:** Single Go binary that reads/writes `expenses.json`. CLI built with urfave/cli v2. Data stored in user-specified JSON file synced via Dropbox/Nextcloud.

**Tech Stack:** Go 1.21+, urfave/cli v2, Go stdlib JSON

---

## File Structure

```
xtrk/
├── devenv.nix                    # Dev environment with Go tooling
├── go.mod                        # Module definition
├── go.sum                        # Dependencies
├── cmd/
│   └── xtrk/
│       └── main.go               # Entry point
├── internal/
│   ├── models/
│   │   └── expense.go            # Data types
│   ├── storage/
│   │   └── storage.go            # JSON read/write
│   ├── commands/
│   │   ├── add.go                # add command
│   │   ├── list.go               # list command
│   │   ├── summary.go            # summary command
│   │   ├── balance.go            # balance command
│   │   └── config.go             # config command
│   └── completion/
│       └── completion.go         # Shell completion
└── tests/
    └── storage_test.go           # Storage tests
```

---

## Task 1: Project Scaffold

**Files:**
- Create: `devenv.nix`
- Create: `go.mod`
- Create: `cmd/xtrk/main.go`
- Create: `internal/models/expense.go`
- Create: `internal/storage/storage.go`

- [ ] **Step 1: Create devenv.nix**

```nix
{ pkgs ? import <nixpkgs> { } }:
pkgs.mkShell {
  buildInputs = with pkgs; [
    go_1_21
    gopls
    delve
  ];
}
```

- [ ] **Step 2: Create go.mod**

```bash
cd /home/arthur/Code/xtrk && go mod init github.com/USER/xtrk
```

- [ ] **Step 3: Create internal/models/expense.go**

```go
package models

import "time"

type Config struct {
    DefaultSplit map[string]float64 `json:"default_split"`
    Currency     string             `json:"currency"`
    People       []string           `json:"people"`
}

type Expense struct {
    ID          string             `json:"id"`
    Date        string             `json:"date"`
    Amount      float64            `json:"amount"`
    Category    string             `json:"category"`
    Description string             `json:"description"`
    PaidBy      string             `json:"paid_by"`
    CustomSplit bool               `json:"custom_split"`
    Split       map[string]float64 `json:"split,omitempty"`
    CreatedAt   time.Time          `json:"created_at"`
}

type ExpensesFile struct {
    Config   Config    `json:"config"`
    Expenses []Expense `json:"expenses"`
}
```

- [ ] **Step 4: Create internal/storage/storage.go**

```go
package storage

import (
    "encoding/json"
    "os"
    "github.com/USER/xtrk/internal/models"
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
```

- [ ] **Step 5: Create cmd/xtrk/main.go**

```go
package main

import (
    "os"
    "github.com/urfave/cli/v2"
)

func main() {
    app := &cli.App{
        Name:  "xtrk",
        Usage: "Expense tracker for couples",
    }

    app.Run(os.Args)
}
```

- [ ] **Step 6: Install dependencies and verify build**

Run: `go mod tidy && go build ./cmd/xtrk`
Expected: Builds without errors

- [ ] **Step 7: Commit**

```bash
git add -A && git commit -m "feat: project scaffold with basic structure"
```

---

## Task 2: Add Command

**Files:**
- Modify: `internal/models/expense.go`
- Modify: `internal/storage/storage.go`
- Modify: `cmd/xtrk/main.go`
- Create: `internal/commands/add.go`
- Create: `tests/add_test.go`

- [ ] **Step 1: Add UUID generation to models/expense.go**

```go
import (
    "time"
    "github.com/google/uuid"
)

func GenerateID() string {
    return uuid.New().String()[:8]
}
```

- [ ] **Step 2: Create internal/commands/add.go**

```go
package commands

import (
    "fmt"
    "time"
    "github.com/urfave/cli/v2"
    "github.com/USER/xtrk/internal/models"
    "github.com/USER/xtrk/internal/storage"
)

func Add(storage *storage.Storage) *cli.Command {
    return &cli.Command{
        Name:  "add",
        Usage: "Add a new expense",
        Flags: []cli.Flag{
            &cli.FloatFlag{Name: "amount", Required: true},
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
```

- [ ] **Step 3: Register add command in main.go**

```go
import (
    "github.com/USER/xtrk/internal/storage"
    "github.com/USER/xtrk/internal/commands"
)

func main() {
    storage := storage.New("expenses.json")
    app := &cli.App{
        Name:  "xtrk",
        Usage: "Expense tracker for couples",
        Commands: []*cli.Command{
            commands.Add(storage),
        },
    }
    app.Run(os.Args)
}
```

- [ ] **Step 4: Run build to verify**

Run: `go build ./cmd/xtrk && ./xtrk add --help`
Expected: Shows add command help

- [ ] **Step 5: Commit**

```bash
git add -A && git commit -m "feat: add command"
```

---

## Task 3: List Command

**Files:**
- Create: `internal/commands/list.go`
- Modify: `cmd/xtrk/main.go`

- [ ] **Step 1: Create internal/commands/list.go**

```go
package commands

import (
    "fmt"
    "github.com/urfave/cli/v2"
    "github.com/USER/xtrk/internal/storage"
)

func List(storage *storage.Storage) *cli.Command {
    return &cli.Command{
        Name:  "list",
        Usage: "List expenses",
        Flags: []cli.Flag{
            &cli.StringFlag{Name: "category"},
            &cli.StringFlag{Name: "month"},
        },
        Action: func(c *cli.Context) error {
            data, err := storage.Load()
            if err != nil {
                return err
            }

            for _, exp := range data.Expenses {
                if c.String("category") != "" && exp.Category != c.String("category") {
                    continue
                }
                if c.String("month") != "" && exp.Date[:7] != c.String("month") {
                    continue
                }
                fmt.Printf("%s | %s | %.2f | %s | %s\n",
                    exp.Date, exp.Category, exp.Amount, exp.Description, exp.PaidBy)
            }
            return nil
        },
    }
}
```

- [ ] **Step 2: Register list command in main.go**

Add to Commands slice: `commands.List(storage)`

- [ ] **Step 3: Verify build and test**

Run: `go build ./cmd/xtrk && ./xtrk list`
Expected: No errors

- [ ] **Step 4: Commit**

```bash
git add -A && git commit -m "feat: list command"
```

---

## Task 4: Summary Command

**Files:**
- Create: `internal/commands/summary.go`

- [ ] **Step 1: Create internal/commands/summary.go**

```go
package commands

import (
    "fmt"
    "github.com/urfave/cli/v2"
    "github.com/USER/xtrk/internal/storage"
)

func Summary(storage *storage.Storage) *cli.Command {
    return &cli.Command{
        Name:  "summary",
        Usage: "Show monthly summary by category",
        Flags: []cli.Flag{
            &cli.StringFlag{Name: "month"},
        },
        Action: func(c *cli.Context) error {
            data, err := storage.Load()
            if err != nil {
                return err
            }

            month := c.String("month")
            if month == "" {
                month = time.Now().Format("2006-01")
            }

            totals := make(map[string]float64)
            for _, exp := range data.Expenses {
                if exp.Date[:7] != month {
                    continue
                }
                totals[exp.Category] += exp.Amount
            }

            fmt.Printf("Summary for %s:\n", month)
            var total float64
            for cat, amt := range totals {
                fmt.Printf("  %s: %.2f\n", cat, amt)
                total += amt
            }
            fmt.Printf("  Total: %.2f\n", total)
            return nil
        },
    }
}
```

- [ ] **Step 2: Register summary command in main.go**

Add to Commands slice: `commands.Summary(storage)`

- [ ] **Step 3: Verify build**

Run: `go build ./cmd/xtrk && ./xtrk summary --help`

- [ ] **Step 4: Commit**

```bash
git add -A && git commit -m "feat: summary command"
```

---

## Task 5: Balance Command

**Files:**
- Create: `internal/commands/balance.go`

- [ ] **Step 1: Create internal/commands/balance.go**

```go
package commands

import (
    "fmt"
    "github.com/urfave/cli/v2"
    "github.com/USER/xtrk/internal/storage"
)

func Balance(storage *storage.Storage) *cli.Command {
    return &cli.Command{
        Name:  "balance",
        Usage: "Calculate who owes whom",
        Flags: []cli.Flag{
            &cli.StringFlag{Name: "month"},
        },
        Action: func(c *cli.Context) error {
            data, err := storage.Load()
            if err != nil {
                return err
            }

            month := c.String("month")
            if month == "" {
                month = time.Now().Format("2006-01")
            }

            balances := make(map[string]float64)
            for _, person := range data.Config.People {
                balances[person] = 0
            }

            for _, exp := range data.Expenses {
                if exp.Date[:7] != month {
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

            fmt.Printf("Balance for %s:\n", month)
            for person, balance := range balances {
                fmt.Printf("  %s: %.2f\n", person, balance)
            }
            return nil
        },
    }
}
```

- [ ] **Step 2: Register balance command in main.go**

Add to Commands slice: `commands.Balance(storage)`

- [ ] **Step 3: Verify build**

Run: `go build ./cmd/xtrk && ./xtrk balance --help`

- [ ] **Step 4: Commit**

```bash
git add -A && git commit -m "feat: balance command"
```

---

## Task 6: Config Command

**Files:**
- Create: `internal/commands/config.go`

- [ ] **Step 1: Create internal/commands/config.go**

```go
package commands

import (
    "fmt"
    "github.com/urfave/cli/v2"
    "github.com/USER/xtrk/internal/storage"
)

func Config(storage *storage.Storage) *cli.Command {
    return &cli.Command{
        Name:  "config",
        Usage: "View or modify config",
        Flags: []cli.Flag{
            &cli.StringFlag{Name: "set"},
            &cli.BoolFlag{Name: "show"},
        },
        Action: func(c *cli.Context) error {
            data, err := storage.Load()
            if err != nil {
                return err
            }

            if c.Bool("show") {
                fmt.Printf("Currency: %s\n", data.Config.Currency)
                fmt.Printf("People: %v\n", data.Config.People)
                fmt.Printf("Default Split: %v\n", data.Config.DefaultSplit)
                return nil
            }

            if c.String("set") != "" {
                // Parse and update config
                // Format: key=value pairs
                return nil
            }

            return nil
        },
    }
}
```

- [ ] **Step 2: Register config command in main.go**

Add to Commands slice: `commands.Config(storage)`

- [ ] **Step 3: Verify build**

Run: `go build ./cmd/xtrk && ./xtrk config --show`

- [ ] **Step 4: Commit**

```bash
git add -A && git commit -m "feat: config command"
```

---

## Task 7: Shell Completion

**Files:**
- Create: `internal/commands/completion.go`
- Modify: `cmd/xtrk/main.go`

- [ ] **Step 1: Create internal/commands/completion.go**

```go
package commands

import (
    "github.com/urfave/cli/v2"
)

func Completion() *cli.Command {
    return &cli.Command{
        Name:  "completion",
        Usage: "Generate shell completion script",
        Flags: []cli.Flag{
            &cli.StringFlag{Name: "shell", DefaultText: "bash"},
        },
        Action: func(c *cli.Context) error {
            switch c.String("shell") {
            case "bash":
                cli.EnableBashCompletion()
            case "zsh":
                cli.EnableZshCompletion()
            case "fish":
                cli.EnableFishCompletion()
            }
            return nil
        },
    }
}
```

Note: urfave/cli v2 handles completion automatically when Enable* functions are called before app runs. For full completion support with categories, implement custom complete hooks per command.

- [ ] **Step 2: Register completion command in main.go**

Add to Commands slice: `commands.Completion()`

- [ ] **Step 3: Verify build**

Run: `go build ./cmd/xtrk && ./xtrk completion --help`

- [ ] **Step 4: Commit**

```bash
git add -A && git commit -m "feat: completion command"
```

---

## Task 8: Testing

**Files:**
- Create: `tests/storage_test.go`
- Create: `tests/commands_test.go`

- [ ] **Step 1: Create tests/storage_test.go**

```go
package tests

import (
    "os"
    "testing"
    "github.com/USER/xtrk/internal/storage"
    "github.com/USER/xtrk/internal/models"
)

func TestStorageLoadSave(t *testing.T) {
    tmp := "/tmp/test_expenses.json"
    s := storage.New(tmp)
    defer os.Remove(tmp)

    data := &models.ExpensesFile{
        Config: models.Config{
            Currency: "EUR",
            People:  []string{"a", "b"},
            DefaultSplit: map[string]float64{"a": 0.65, "b": 0.35},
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
}

func TestStorageAddExpense(t *testing.T) {
    tmp := "/tmp/test_expenses2.json"
    s := storage.New(tmp)
    defer os.Remove(tmp)

    data := &models.ExpensesFile{
        Config: models.Config{
            Currency: "EUR",
            People:  []string{"a", "b"},
            DefaultSplit: map[string]float64{"a": 0.65, "b": 0.35},
        },
        Expenses: []models.Expense{},
    }
    s.Save(data)

    data.Expenses = append(data.Expenses, models.Expense{
        ID:       "test123",
        Amount:   50.00,
        Category: "food",
    })
    s.Save(data)

    loaded, _ := s.Load()
    if len(loaded.Expenses) != 1 {
        t.Errorf("expected 1 expense, got %d", len(loaded.Expenses))
    }
}
```

- [ ] **Step 2: Run tests**

Run: `go test ./tests/... -v`
Expected: PASS

- [ ] **Step 3: Commit**

```bash
git add -A && git commit -m "test: add storage tests"
```

---

## Task 9: First Integration Test

**Files:**
- Create: `tests/integration_test.go`

- [ ] **Step 1: Create tests/integration_test.go**

```go
package tests

import (
    "os"
    "os/exec"
    "testing"
)

func TestFullWorkflow(t *testing.T) {
    tmp := "/tmp/xtrk_integration.json"
    defer os.Remove(tmp)

    os.Setenv("XTRK_DATA", tmp)
    cmd := exec.Command("go", "run", "./cmd/xtrk", "add",
        "--amount", "100",
        "--description", "Test expense",
        "--category", "food")
    cmd.Env = append(os.Environ(), "XTRK_DATA="+tmp)
    if err := cmd.Run(); err != nil {
        t.Fatal(err)
    }
}
```

- [ ] **Step 2: Commit**

```bash
git add -A && git commit -m "test: add integration test"
```

---

## Execution Options

**Plan complete and saved to `docs/superpowers/plans/2026-06-14-xtrk-implementation.md`. Two execution options:**

**1. Subagent-Driven (recommended)** - I dispatch a fresh subagent per task, review between tasks, fast iteration

**2. Inline Execution** - Execute tasks in this session using executing-plans, batch execution with checkpoints

**Which approach?**
