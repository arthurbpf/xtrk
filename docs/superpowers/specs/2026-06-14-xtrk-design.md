# xtrk — Expense Tracker CLI

## Overview

xtrk is a CLI tool for couples to track shared expenses and calculate who owes whom. It stores expenses in a shared JSON file synced via Dropbox/Nextcloud.

## Data Model

**File:** `expenses.json`

```json
{
  "config": {
    "default_split": { "arthur": 0.65, "girlfriend": 0.35 },
    "currency": "EUR",
    "people": ["arthur", "girlfriend"]
  },
  "expenses": [
    {
      "id": "a1b2c3d4",
      "date": "2026-06-14",
      "amount": 45.50,
      "category": "food",
      "description": "Grocery run at Coop",
      "paid_by": "arthur",
      "custom_split": false,
      "created_at": "2026-06-14T10:30:00Z"
    }
  ]
}
```

- `config.default_split` applies to all expenses where `custom_split` is `false`
- `custom_split: true` expenses override with their own `split` map
- `id` is a short UUID
- `split` uses named keys (e.g., `{"arthur": 0.65, "girlfriend": 0.35}`) rather than positional values

## CLI Interface

```bash
xtrk add --amount 45.50 --description "Grocery run at Coop" --category food
xtrk add --amount 100.00 --description "Restaurant" --category dinner --split-override arthur:0.80,girlfriend:0.20
xtrk add --amount 30.00 --description "Fuel" --date 2026-06-10

xtrk summary                          # Current month breakdown by category
xtrk summary --month 2026-06         # Specific month
xtrk balance                         # Who owes whom at month end
xtrk balance --month 2026-06

xtrk config --set default_split=arthur:0.70,girlfriend:0.30
xtrk config --show

xtrk list                            # Recent expenses
xtrk list --category food --month 2026-06
```

### Flags

- `--amount` (required for add) — decimal value
- `--description` (required for add) — free text
- `--category` — free-form tag, defaults to "uncategorized"
- `--date` — ISO date YYYY-MM-DD, defaults to today
- `--split-override` — format `person1:0.50,person2:0.50`
- `--month` — format YYYY-MM for filtering

## Implementation

- **Language:** Go
- **Storage:** Single `expenses.json` file
- **Sync:** File lives in Dropbox/Nextcloud shared folder; no locking
- **CLI:** urfave/cli or cobra
- **JSON:** Go stdlib `encoding/json`
- **Dev Environment:** `devenv.nix` for Go tooling (go, gopls, delve, etc.)

## Commands

| Command | Description |
|---------|-------------|
| `add` | Add new expense |
| `list` | Show recent expenses, optionally filtered |
| `summary` | Monthly category breakdown |
| `balance` | Calculate who owes whom |
| `config` | View/modify config |

## Storage & Sync

- JSON file in user-specified path (e.g., `~/Dropbox/xtrk/expenses.json`)
- Config stored in `~/.xtrk/config.json` pointing to data file
- No conflict resolution — last write wins (acceptable for 2 users)

## Shell Autocomplete

```bash
xtrk completion bash > /etc/bash_completion.d/xtrk
xtrk completion zsh > /usr/local/share/zsh/site-functions/_xtrk
xtrk completion fish > ~/.config/fish/completions/xtrk.fish
```

- Flags autocomplete from command definitions
- Categories autocomplete from previously-used categories in `expenses.json`
- People names autocomplete from `config.people`
- Split override values autocomplete from people names

## Future Considerations (Out of Scope for v1)

- Multi-device sync with conflict detection
- Budget limits per category
- Export to CSV/Excel
- Recurring expenses
