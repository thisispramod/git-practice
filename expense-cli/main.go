package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"text/tabwriter"
)

const defaultFile = "expenses.json"

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	if len(args) < 1 {
		printUsage(stderr)
		return fmt.Errorf("%w: please specify add, list, or summary", ErrUnknownSubcommand)
	}

	switch args[0] {
	case "add":
		return handleAdd(args[1:], stdout, stderr)
	case "list":
		return handleList(args[1:], stdout, stderr)
	case "summary":
		return handleSummary(args[1:], stdout, stderr)
	case "-h", "--help", "help":
		printUsage(stdout)
		return nil
	default:
		printUsage(stderr)
		return fmt.Errorf("%w %q: expected add, list, or summary", ErrUnknownSubcommand, args[0])
	}
}

func handleAdd(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("add", flag.ContinueOnError)
	fs.SetOutput(stderr)

	desc := fs.String("desc", "", "Expense description (required)")
	amount := fs.Float64("amount", 0, "Expense amount > 0 (required)")
	category := fs.String("category", "general", "Expense category")
	file := fs.String("file", defaultFile, "Path to JSON storage file")

	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected positional arguments %v (use flags like -desc, -amount, -category)", fs.Args())
	}

	store := NewJSONStore(*file)
	exp, err := store.Add(*desc, *category, *amount)
	if err != nil {
		return fmt.Errorf("failed to add expense: %w (example: expense-cli add -desc \"Lunch\" -amount 250 -category food)", err)
	}

	fmt.Fprintf(stdout, "Added expense #%d: %s [%s] - ₹%.2f\n", exp.ID, exp.Description, exp.Category, exp.Amount)
	return nil
}

func handleList(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("list", flag.ContinueOnError)
	fs.SetOutput(stderr)

	category := fs.String("category", "", "Filter expenses by category (optional)")
	file := fs.String("file", defaultFile, "Path to JSON storage file")

	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected positional arguments %v", fs.Args())
	}

	store := NewJSONStore(*file)
	expenses, err := store.List(*category)
	if err != nil {
		return fmt.Errorf("failed to list expenses: %w", err)
	}

	if len(expenses) == 0 {
		fmt.Fprintln(stdout, "No expenses found.")
		return nil
	}

	w := tabwriter.NewWriter(stdout, 0, 0, 3, ' ', 0)
	fmt.Fprintln(w, "ID\tDATE\tCATEGORY\tDESCRIPTION\tAMOUNT")
	for _, exp := range expenses {
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%.2f\n",
			exp.ID,
			exp.CreatedAt.Format("2006-01-02"),
			exp.Category,
			exp.Description,
			exp.Amount,
		)
	}
	return w.Flush()
}

func handleSummary(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("summary", flag.ContinueOnError)
	fs.SetOutput(stderr)

	file := fs.String("file", defaultFile, "Path to JSON storage file")

	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected positional arguments %v", fs.Args())
	}

	store := NewJSONStore(*file)
	report, err := store.Summary()
	if err != nil {
		return fmt.Errorf("failed to summarize expenses: %w", err)
	}

	fmt.Fprintf(stdout, "Total Expenses: %d\n", report.TotalCount)
	fmt.Fprintf(stdout, "Total Spent:    %.2f\n", report.TotalAmount)

	if len(report.ByCategory) > 0 {
		fmt.Fprintln(stdout, "\nBreakdown by Category:")
		w := tabwriter.NewWriter(stdout, 0, 0, 3, ' ', 0)
		fmt.Fprintln(w, "CATEGORY\tCOUNT\tTOTAL")
		for _, cat := range report.ByCategory {
			fmt.Fprintf(w, "%s\t%d\t%.2f\n", cat.Category, cat.Count, cat.Total)
		}
		return w.Flush()
	}

	return nil
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, `Usage: expense-cli <command> [flags]

Commands:
  add       Add a new expense (-desc, -amount, -category, -file)
  list      List recorded expenses (-category, -file)
  summary   Show total spend and category breakdown (-file)

Run "expense-cli <command> -h" for command-specific flags.`)
}
