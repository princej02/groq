package csv

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// ReadOptions holds configuration for reading CSV files
type ReadOptions struct {
	Comma            rune // Field delimiter (default: ',')
	Comment          rune // Comment character (default: 0 = none)
	FieldsPerRecord  int  // Number of fields per record (default: 0 = variable)
	TrimLeadingSpace bool // Trim leading space (default: false)
	LazyQuotes       bool // Lazy quotes handling (default: false)
}

// DefaultOptions returns default CSV reading options
func DefaultOptions() ReadOptions {
	return ReadOptions{
		Comma:            ',',
		Comment:          0,
		FieldsPerRecord:  0,
		TrimLeadingSpace: false,
		LazyQuotes:       false,
	}
}

// Read reads a CSV file and returns records
func Read(path string) [][]string {
	return ReadWithOptions(path, DefaultOptions())
}

// ReadWithOptions reads a CSV file with custom options
func ReadWithOptions(path string, opts ReadOptions) [][]string {
	// Validate file extension
	if ext := filepath.Ext(path); strings.ToLower(ext) != ".csv" {
		fmt.Fprintf(os.Stderr, "error: file '%s' should have .csv extension (got '%s')\n", path, ext)
		os.Exit(1)
	}

	// Open file
	file, err := os.Open(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error opening file '%s': %v\n", path, err)
		os.Exit(1)
	}
	defer file.Close()

	// Create CSV reader
	r := csv.NewReader(file)
	
	// Apply options
	r.Comma = opts.Comma
	r.Comment = opts.Comment
	r.FieldsPerRecord = opts.FieldsPerRecord
	r.TrimLeadingSpace = opts.TrimLeadingSpace
	r.LazyQuotes = opts.LazyQuotes

	// Read all records
	records, err := r.ReadAll()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading CSV file '%s': %v\n", path, err)
		os.Exit(1)
	}

	// Validate at least header row exists
	if len(records) == 0 {
		fmt.Fprintf(os.Stderr, "error: CSV file '%s' is empty\n", path)
		os.Exit(1)
	}

	return records
}

// ReadLarge reads a CSV file line by line (for large files)
func ReadLarge(path string, callback func(record []string) error) error {
	return ReadLargeWithOptions(path, DefaultOptions(), callback)
}

// ReadLargeWithOptions reads a large CSV file line by line with options
func ReadLargeWithOptions(path string, opts ReadOptions, callback func(record []string) error) error {
	// Validate file extension
	if ext := filepath.Ext(path); strings.ToLower(ext) != ".csv" {
		return fmt.Errorf("file '%s' should have .csv extension (got '%s')", path, ext)
	}

	// Open file
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("error opening file: %w", err)
	}
	defer file.Close()

	// Create CSV reader
	r := csv.NewReader(file)
	r.Comma = opts.Comma
	r.Comment = opts.Comment
	r.FieldsPerRecord = opts.FieldsPerRecord
	r.TrimLeadingSpace = opts.TrimLeadingSpace
	r.LazyQuotes = opts.LazyQuotes

	// Read header
	header, err := r.Read()
	if err != nil {
		return fmt.Errorf("error reading header: %w", err)
	}
	
	// Callback for header (optional)
	if err := callback(header); err != nil {
		return err
	}

	// Read records one by one
	lineNum := 1
	for {
		record, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("error reading line %d: %w", lineNum, err)
		}
		
		if err := callback(record); err != nil {
			return err
		}
		lineNum++
	}

	return nil
}

// ReadWithHeader returns records with header separately
func ReadWithHeader(path string) (header []string, records [][]string) {
	allRecords := Read(path)
	if len(allRecords) == 0 {
		return nil, nil
	}
	return allRecords[0], allRecords[1:]
}

// MustRead reads CSV and panics on error (useful for tests)
func MustRead(path string) [][]string {
	records, err := MustReadWithError(path)
	if err != nil {
		panic(err)
	}
	return records
}

// MustReadWithError reads CSV and returns error instead of exiting
func MustReadWithError(path string) ([][]string, error) {
	// Validate file extension
	if ext := filepath.Ext(path); strings.ToLower(ext) != ".csv" {
		return nil, fmt.Errorf("file '%s' should have .csv extension (got '%s')", path, ext)
	}

	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("error opening file: %w", err)
	}
	defer file.Close()

	r := csv.NewReader(file)
	records, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("error reading CSV: %w", err)
	}

	if len(records) == 0 {
		return nil, fmt.Errorf("CSV file is empty")
	}

	return records, nil
}

// GetColumn returns a specific column as a slice
func GetColumn(records [][]string, colName string) ([]string, error) {
	if len(records) == 0 {
		return nil, fmt.Errorf("no records")
	}
	
	header := records[0]
	colIndex := -1
	for i, name := range header {
		if strings.EqualFold(name, colName) {
			colIndex = i
			break
		}
	}
	
	if colIndex == -1 {
		return nil, fmt.Errorf("column '%s' not found", colName)
	}
	
	result := make([]string, len(records)-1)
	for i := 1; i < len(records); i++ {
		if colIndex < len(records[i]) {
			result[i-1] = records[i][colIndex]
		}
	}
	
	return result, nil
}

// GetRow returns a specific row by index
func GetRow(records [][]string, rowIndex int) ([]string, error) {
	if rowIndex < 0 || rowIndex >= len(records) {
		return nil, fmt.Errorf("row index %d out of range [0, %d]", rowIndex, len(records)-1)
	}
	return records[rowIndex], nil
}

// Info returns information about the CSV file
func Info(path string) (int, int, error) {
	records, err := MustReadWithError(path)
	if err != nil {
		return 0, 0, err
	}
	
	rows := len(records)
	cols := 0
	if rows > 0 {
		cols = len(records[0])
	}
	
	return rows, cols, nil
}