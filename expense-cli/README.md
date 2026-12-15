# Expense Tracker CLI (Go)

A strictly typed command-line expense tracker built in Go that persists records to a local JSON file.

## Features

- **Add** expenses with description, amount, and category.
- **List** all recorded expenses or filter by category.
- **Summary** view showing total expense count, total spend, and per-category breakdown.
- **Atomic JSON storage** with strict input validation and helpful error messages.

## Build & Run

```bash
# Build the binary
go build -o expense-cli .

# Or run directly via go run
go run . <command> [flags]
```

## Usage Examples

### 1. Add an Expense

```bash
./expense-cli add -desc "Team Lunch" -amount 450.75 -category food
./expense-cli add -desc "Cab to Office" -amount 220 -category transport
```

_Flags:_

- `-desc` (required): Description of the expense.
- `-amount` (required): Positive number greater than `0`.
- `-category` (optional, default: `"general"`): Category label.
- `-file` (optional, default: `"expenses.json"`): Custom JSON file path.

### 2. List Expenses

```bash
# List all expenses
./expense-cli list

# Filter by category
./expense-cli list -category food
```

### 3. View Summary

```bash
./expense-cli summary
```

## Running Tests

```bash
go test -v ./...
```
