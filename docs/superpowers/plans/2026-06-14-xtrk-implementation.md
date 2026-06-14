# xtrk Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a working xtrk CLI for tracking shared expenses with configurable splits and monthly summaries.

**Architecture:** Single Go binary that reads/writes `expenses.json`. CLI built with urfave/cli v2. Data stored in user-specified JSON file synced via Dropbox/Nextcloud.

**Tech Stack:** Go 1.21+, cobra v1, Go stdlib JSON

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

- [x] **COMPLETED** - Now uses cobra v1 instead of urfave/cli

---

## Task 2: Add Command

**Files:**
- Modify: `internal/models/expense.go`
- Modify: `internal/storage/storage.go`
- Modify: `cmd/xtrk/main.go`
- Create: `internal/commands/add.go`
- Create: `tests/add_test.go`

- [x] **COMPLETED** - Now uses cobra v1

---

## Task 3: List Command

**Files:**
- Create: `internal/commands/list.go`
- Modify: `cmd/xtrk/main.go`

- [ ] **Step 1: Create internal/commands/list.go with cobra**

```go
package commands

import (
    "fmt"
    "github.com/spf13/cobra"
    "xtrk/internal/storage"
)

func ListCmd(storage *storage.Storage) *cobra.Command {
    return &cobra.Command{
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
                if month != "" && exp.Date[:7] != month {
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

Add flags in an init() or in the command setup:
```go
func init() {
    ListCmd.Flags().String("category", "", "Filter by category")
    ListCmd.Flags().String("month", "", "Filter by month (YYYY-MM)")
}
```

- [ ] **Step 2: Register list command in main.go**

```go
rootCmd.AddCommand(commands.ListCmd(storage))
```

- [ ] **Step 3: Verify build and test**

Run: `go build ./cmd/xtrk && ./xtrk list --help`
Expected: Shows list command with --category and --month flags

- [ ] **Step 4: Commit**

```bash
git add -A && git commit -m "feat: list command"
```

---

## Task 4: Summary Command

**Files:**
- Create: `internal/commands/summary.go`

- [ ] **Step 1: Create internal/commands/summary.go with cobra**

```go
package commands

import (
    "fmt"
    "time"
    "github.com/spf13/cobra"
    "xtrk/internal/storage"
)

func SummaryCmd(storage *storage.Storage) *cobra.Command {
    return &cobra.Command{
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

Add to rootCmd: `rootCmd.AddCommand(commands.SummaryCmd(storage))`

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

- [ ] **Step 1: Create internal/commands/balance.go with cobra**

```go
package commands

import (
    "fmt"
    "time"
    "github.com/spf13/cobra"
    "xtrk/internal/storage"
)

func BalanceCmd(storage *storage.Storage) *cobra.Command {
    return &cobra.Command{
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

Add to rootCmd: `rootCmd.AddCommand(commands.BalanceCmd(storage))`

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

- [ ] **Step 1: Create internal/commands/config.go with cobra**

```go
package commands

import (
    "fmt"
    "github.com/spf13/cobra"
    "xtrk/internal/storage"
)

func ConfigCmd(storage *storage.Storage) *cobra.Command {
    return &cobra.Command{
        Use:   "config",
        Short: "View or modify config",
        RunE: func(cmd *cobra.Command, args []string) error {
            data, err := storage.Load()
            if err != nil {
                return err
            }

            show, _ := cmd.Flags().GetBool("show")
            if show {
                fmt.Printf("Currency: %s\n", data.Config.Currency)
                fmt.Printf("People: %v\n", data.Config.People)
                fmt.Printf("Default Split: %v\n", data.Config.DefaultSplit)
                return nil
            }

            return nil
        },
    }
}
```

- [ ] **Step 2: Register config command in main.go**

Add to rootCmd: `rootCmd.AddCommand(commands.ConfigCmd(storage))`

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

- [ ] **Step 1: Create internal/commands/completion.go with cobra**

Cobra has built-in support for shell completion. In main.go, add:

```go
rootCmd.GenBashCompletionFile("bash_completion.sh")
// Or in init():
rootCmd.GenBashCompletionFile(os.Stdin)
```

For full completion support with custom completions for categories and people, use:

```go
package commands

import (
    "github.com/spf13/cobra"
)

func CompletionCmd() *cobra.Command {
    return &cobra.Command{
        Use:   "completion [bash|zsh|fish|powershell]",
        Short: "Generate shell completion script",
        Args:  cobra.ExactValidArgs(1),
        ValidArgs: []string{"bash", "zsh", "fish", "powershell"},
        RunE: func(cmd *cobra.Command, args []string) error {
            switch args[0] {
            case "bash":
                return cmd.Root().GenBashCompletionFile("xtrk.bash")
            case "zsh":
                return cmd.Root().GenZshCompletionFile("_xtrk")
            case "fish":
                return cmd.Root().GenFishCompletionFile("xtrk.fish", true)
            case "powershell":
                return cmd.Root().GenPowerShellCompletionFile("xtrk.ps1")
            }
            return nil
        },
    }
}
```

- [ ] **Step 2: Register completion command in main.go**

Add to rootCmd: `rootCmd.AddCommand(commands.CompletionCmd())`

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
    "xtrk/internal/storage"
    "xtrk/internal/models"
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
