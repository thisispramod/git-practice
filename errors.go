package expense

import fmt

// ValidationError represents invalid user input (e.g., negative amount, empty title).
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf(validation error on %s: %s, e.Field, e.Message)
}

// NotFoundError represents a missing expense ID.
type NotFoundError struct {
	ID int
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf(expense with id %d not found, e.ID)
}

// StorageError wraps unexpected file/database failures.
type StorageError struct {
	Op  string
	Err error
}

func (e *StorageError) Error() string {
	return fmt.Sprintf(storage %s failed: %v, e.Op, e.Err)
}

func (e *StorageError) Unwrap() error {
	return e.Err
}

