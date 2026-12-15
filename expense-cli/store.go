package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var (
	ErrInvalidAmount 		= errors.New("amount must be greater than 0")
	ErrEmptyDescription 	= errors.New("description can not be empty")
	ErrEmptyCategory 		= errors.New("category can not be empty")
	ErrUnknownSubcommand	= errors.New("unknown command")
)

type Expense struct {
	ID	int `json:"id"`
	Description string `json:"description"`
	Category string	`json:"category"`
	Amount float64	`json:"amount"`
	CreatedAt time.Time	`json:"created_at"`
}

type CategorySummary struct {
	Category string
	Count int
	Total float64
}

type SummaryReport struct {
	TotalAmount float64
	TotalCount int
	ByCategory	[]CategorySummary
}

type JSONStore struct {
	FilePath string
}

func NewJSONStore(filePath string) *JSONStore {
	return &JSONStore{FilePath: filePath}
}

func (s *JSONStore) Load() ([]Expense, error){
	data, err := os.ReadFile(s.FilePath)
	if err !=nil{
		if errors.Is(err, os.ErrNotExist){
			return []Expense{}, nil
		}
		return nil, fmt.Errorf("read expenses file %q: %w", s.FilePath, err)
	}
	if len(strings.TrimSpace(string(data))) == 0{
		return []Expense{}, nil
	}

	var expenses []Expense
	if err := json.Unmarshal(data, &expenses); err !=nil {
		return nil, fmt.Errorf("parse JSON in %q: %w", s.FilePath, err)
	}

	return expenses,nil

}

func (s *JSONStore) Save(expenses []Expense) error {
	data, err := json.MarshalIndent(expenses, "", " ")

	if err !=nil{
		return fmt.Errorf("marshal expenses : %w", err)
	}

	dir := filepath.Dir(s.FilePath)
	if err := os.MkdirAll(dir, 0o755); err !=nil{
		return fmt.Errorf("create diretctory %q: %w", dir, err)
	}

	tmpFile, err := os.CreateTemp(dir, "expenses-*.tmp")

	if err !=nil{
		return fmt.Errorf("Create temp file :%w", err)
	}


	tmpName := tmpFile.Name()

	if _, err := tmpFile.Write(data); err !=nil{
		tmpFile.Close()
		os.Remove(tmpName)
		return fmt.Errorf("write temp file : %w", err)
	}

	if err := tmpFile.Close(); err != nil {
		os.Remove(tmpName)
		return fmt.Errorf("close temp file: %w", err)
	}

	if err := os.Rename(tmpName, s.FilePath); err != nil {
		os.Remove(tmpName)
		return fmt.Errorf("replace expenses file: %w", err)
	}

	return nil
}


func (s *JSONStore) Add(description, category string, amount float64) (Expense, error) {
	desc := strings.TrimSpace(description)
	if desc == "" {
		return Expense{}, ErrEmptyDescription
	}

	cat := strings.ToLower(strings.TrimSpace(category))
	if cat == "" {
		return Expense{}, ErrEmptyCategory
	}

	if math.IsNaN(amount) || math.IsInf(amount, 0) || amount <= 0 {
		return Expense{}, fmt.Errorf("%w: got %.2f", ErrInvalidAmount, amount)
	}

	expenses, err := s.Load()
	if err != nil {
		return Expense{}, err
	}

	nextID := 1
	for _, exp := range expenses {
		if exp.ID >= nextID {
			nextID = exp.ID + 1
		}
	}

	roundedAmount := math.Round(amount*100) / 100
	newExp := Expense{
		ID:          nextID,
		Description: desc,
		Category:    cat,
		Amount:      roundedAmount,
		CreatedAt:   time.Now().UTC(),
	}

	expenses = append(expenses, newExp)
	if err := s.Save(expenses); err != nil {
		return Expense{}, err
	}

	return newExp, nil
}

func (s *JSONStore) List(categoryFilter string) ([]Expense, error) {
	expenses, err := s.Load()
	if err != nil {
		return nil, err
	}

	filter := strings.ToLower(strings.TrimSpace(categoryFilter))
	if filter == "" {
		return expenses, nil
	}

	filtered := make([]Expense, 0)
	for _, exp := range expenses {
		if exp.Category == filter {
			filtered = append(filtered, exp)
		}
	}
	return filtered, nil
}

func (s *JSONStore) Summary() (SummaryReport, error) {
	expenses, err := s.Load()
	if err != nil {
		return SummaryReport{}, err
	}

	report := SummaryReport{
		TotalCount: len(expenses),
	}

	categoryTotals := make(map[string]CategorySummary)
	var categoryOrder []string

	for _, exp := range expenses {
		report.TotalAmount += exp.Amount

		entry, exists := categoryTotals[exp.Category]
		if !exists {
			entry = CategorySummary{Category: exp.Category}
			categoryOrder = append(categoryOrder, exp.Category)
		}
		entry.Count++
		entry.Total += exp.Amount
		categoryTotals[exp.Category] = entry
	}

	report.TotalAmount = math.Round(report.TotalAmount*100) / 100
	for _, cat := range categoryOrder {
		entry := categoryTotals[cat]
		entry.Total = math.Round(entry.Total*100) / 100
		report.ByCategory = append(report.ByCategory, entry)
	}

	return report, nil
}