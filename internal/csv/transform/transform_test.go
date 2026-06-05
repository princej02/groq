package transform_test

import (
	"strings"
	"testing"

	"github.com/princej02/groq/internal/csv/transform"
)

func TestLimit(t *testing.T) {
	tests := []struct {
		name     string
		data     [][]string
		limit    int
		expected int
	}{
		{
			name: "normal limit",
			data: [][]string{
				{"Name", "Age", "City"},
				{"Alice", "30", "NYC"},
				{"Bob", "25", "LA"},
				{"Charlie", "35", "Chicago"},
			},
			limit:    2,
			expected: 2,
		},
		{
			name: "limit zero",
			data: [][]string{
				{"Name", "Age", "City"},
				{"Alice", "30", "NYC"},
			},
			limit:    0,
			expected: 0,
		},
		{
			name: "limit greater than data",
			data: [][]string{
				{"Name", "Age", "City"},
				{"Alice", "30", "NYC"},
			},
			limit:    10,
			expected: 2,
		},
		{
			name:     "empty data",
			data:     [][]string{},
			limit:    5,
			expected: 0,
		},
		{
			name: "single row data",
			data: [][]string{
				{"Name", "Age", "City"},
			},
			limit:    1,
			expected: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			originalLen := len(tt.data)
			result := transform.Limit(tt.data, tt.limit)

			if len(result) != tt.expected {
				t.Errorf("Expected %d rows, got %d", tt.expected, len(result))
			}

			// Ensure original data wasn't modified
			if len(tt.data) != originalLen {
				t.Errorf("Original data length changed from %d to %d", originalLen, len(tt.data))
			}
		})
	}
}

func TestSelect(t *testing.T) {
	data := [][]string{
		{"Name", "Age", "City", "Email"},
		{"Alice", "30", "NYC", "alice@example.com"},
		{"Bob", "25", "LA", "bob@example.com"},
		{"Charlie", "35", "Chicago", "charlie@example.com"},
	}

	tests := []struct {
		name        string
		cols        []string
		expected    [][]string
		expectError bool
		errContains string
	}{
		{
			name: "select single column",
			cols: []string{"Name"},
			expected: [][]string{
				{"Name"},
				{"Alice"},
				{"Bob"},
				{"Charlie"},
			},
			expectError: false,
		},
		{
			name: "select multiple columns",
			cols: []string{"Name", "City"},
			expected: [][]string{
				{"Name", "City"},
				{"Alice", "NYC"},
				{"Bob", "LA"},
				{"Charlie", "Chicago"},
			},
			expectError: false,
		},
		{
			name: "select columns in different order",
			cols: []string{"Email", "Name", "Age"},
			expected: [][]string{
				{"Email", "Name", "Age"},
				{"alice@example.com", "Alice", "30"},
				{"bob@example.com", "Bob", "25"},
				{"charlie@example.com", "Charlie", "35"},
			},
			expectError: false,
		},
		{
			name: "case insensitive column names",
			cols: []string{"name", "CITY"},
			expected: [][]string{
				{"Name", "City"},
				{"Alice", "NYC"},
				{"Bob", "LA"},
				{"Charlie", "Chicago"},
			},
			expectError: false,
		},
		{
			name:        "missing column returns error",
			cols:        []string{"Name", "Invalid"},
			expected:    nil,
			expectError: true,
			errContains: "columns not found",
		},
		{
			name: "duplicate columns",
			cols: []string{"Name", "Name", "Age"},
			expected: [][]string{
				{"Name", "Name", "Age"},
				{"Alice", "Alice", "30"},
				{"Bob", "Bob", "25"},
				{"Charlie", "Charlie", "35"},
			},
			expectError: false,
		},
		{
			name: "empty cols slice",
			cols: []string{},
			expected: [][]string{},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := transform.Select(data, tt.cols)

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
				if tt.errContains != "" && err != nil {
					if !strings.Contains(err.Error(), tt.errContains) {
						t.Errorf("Expected error to contain '%s', got '%s'", tt.errContains, err.Error())
					}
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			// Check dimensions
			if len(result) != len(tt.expected) {
				t.Errorf("Expected %d rows, got %d", len(tt.expected), len(result))
				return
			}

			// Check content
			for i := 0; i < len(result); i++ {
				if len(result[i]) != len(tt.expected[i]) {
					t.Errorf("Row %d: expected %d columns, got %d", i, len(tt.expected[i]), len(result[i]))
					continue
				}
				for j := 0; j < len(result[i]); j++ {
					if result[i][j] != tt.expected[i][j] {
						t.Errorf("Row %d, Col %d: expected '%s', got '%s'", i, j, tt.expected[i][j], result[i][j])
					}
				}
			}
		})
	}
}

func TestSelectEmptyData(t *testing.T) {
	result, err := transform.Select([][]string{}, []string{"Name"})
	
	if err == nil {
		t.Errorf("Expected error for empty data, got none")
	}
	
	if result != nil {
		t.Errorf("Expected nil result, got %v", result)
	}
}

func TestSelectWithMissingValues(t *testing.T) {
	data := [][]string{
		{"Name", "Age", "City"},
		{"Alice", "30", "NYC"},
		{"Bob", "25"}, // Missing City
		{"Charlie", "35", "Chicago"},
	}

	result, err := transform.Select(data, []string{"Name", "City"})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	// Row with missing value should have empty string
	if result[2][1] != "" {
		t.Errorf("Expected empty string for missing City, got '%s'", result[2][1])
	}
}

func TestFilter(t *testing.T) {
	data := [][]string{
		{"Name", "Age", "City", "Salary"},
		{"Alice", "30", "NYC", "75000"},
		{"Bob", "25", "LA", "65000"},
		{"Charlie", "35", "Chicago", "85000"},
		{"Diana", "28", "NYC", "70000"},
		{"Eve", "40", "Boston", "90000"},
	}

	tests := []struct {
		name        string
		column      string
		op          transform.Operator
		value       string
		expected    [][]string
		expectError bool
		errContains string
	}{
		{
			name:   "equal - string",
			column: "City",
			op:     transform.OpEqual,
			value:  "NYC",
			expected: [][]string{
				{"Name", "Age", "City", "Salary"},
				{"Alice", "30", "NYC", "75000"},
				{"Diana", "28", "NYC", "70000"},
			},
			expectError: false,
		},
		{
			name:   "equal - case insensitive",
			column: "City",
			op:     transform.OpEqual,
			value:  "nyc",
			expected: [][]string{
				{"Name", "Age", "City", "Salary"},
				{"Alice", "30", "NYC", "75000"},
				{"Diana", "28", "NYC", "70000"},
			},
			expectError: false,
		},
		{
			name:   "not equal",
			column: "City",
			op:     transform.OpNotEqual,
			value:  "NYC",
			expected: [][]string{
				{"Name", "Age", "City", "Salary"},
				{"Bob", "25", "LA", "65000"},
				{"Charlie", "35", "Chicago", "85000"},
				{"Eve", "40", "Boston", "90000"},
			},
			expectError: false,
		},
		{
			name:   "contains",
			column: "Name",
			op:     transform.OpContains,
			value:  "li",
			expected: [][]string{
				{"Name", "Age", "City", "Salary"},
				{"Alice", "30", "NYC", "75000"},
				{"Charlie", "35", "Chicago", "85000"},
			},
			expectError: false,
		},
		{
			name:   "not contains",
			column: "Name",
			op:     transform.OpNotContains,
			value:  "a",
			expected: [][]string{
				{"Name", "Age", "City", "Salary"},
				{"Bob", "25", "LA", "65000"},
				{"Eve", "40", "Boston", "90000"},
			},
			expectError: false,
		},
		{
			name:   "greater than - numeric",
			column: "Age",
			op:     transform.OpGreater,
			value:  "30",
			expected: [][]string{
				{"Name", "Age", "City", "Salary"},
				{"Charlie", "35", "Chicago", "85000"},
				{"Eve", "40", "Boston", "90000"},
			},
			expectError: false,
		},
		{
			name:   "less than - numeric",
			column: "Age",
			op:     transform.OpLess,
			value:  "30",
			expected: [][]string{
				{"Name", "Age", "City", "Salary"},
				{"Bob", "25", "LA", "65000"},
				{"Diana", "28", "NYC", "70000"},
			},
			expectError: false,
		},
		{
			name:   "greater than or equal",
			column: "Salary",
			op:     transform.OpGreaterEq,
			value:  "85000",
			expected: [][]string{
				{"Name", "Age", "City", "Salary"},
				{"Charlie", "35", "Chicago", "85000"},
				{"Eve", "40", "Boston", "90000"},
			},
			expectError: false,
		},
		{
			name:   "less than or equal",
			column: "Salary",
			op:     transform.OpLessEq,
			value:  "70000",
			expected: [][]string{
				{"Name", "Age", "City", "Salary"},
				{"Bob", "25", "LA", "65000"},      // Fixed: removed Alice (75000 > 70000)
				{"Diana", "28", "NYC", "70000"},
			},
			expectError: false,
		},
		{
			name:        "column not found",
			column:      "Invalid",
			op:          transform.OpEqual,
			value:       "test",
			expected:    nil,
			expectError: true,
			errContains: "column 'Invalid' not found",  // Fixed to match your error message
		},
		{
			name:        "empty data",
			column:      "Name",
			op:          transform.OpEqual,
			value:       "test",
			expected:    nil,
			expectError: true,
			errContains: "empty data",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create fresh data for each test to avoid mutation
			testData := make([][]string, len(data))
			copy(testData, data)
			
			if tt.name == "empty data" {
				testData = [][]string{}
			}

			// Changed from FilterAdvanced to Filter
			result, err := transform.Filter(testData, tt.column, tt.op, tt.value)

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
				if tt.errContains != "" && err != nil {
					if !strings.Contains(err.Error(), tt.errContains) {
						t.Errorf("Expected error to contain '%s', got '%s'", tt.errContains, err.Error())
					}
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			// Check dimensions
			if len(result) != len(tt.expected) {
				t.Errorf("Expected %d rows, got %d", len(tt.expected), len(result))
				return
			}

			// Check content
			for i := 0; i < len(result); i++ {
				if len(result[i]) != len(tt.expected[i]) {
					t.Errorf("Row %d: expected %d columns, got %d", i, len(tt.expected[i]), len(result[i]))
					continue
				}
				for j := 0; j < len(result[i]); j++ {
					if result[i][j] != tt.expected[i][j] {
						t.Errorf("Row %d, Col %d: expected '%s', got '%s'", i, j, tt.expected[i][j], result[i][j])
					}
				}
			}
		})
	}
}

func TestFilterNumericStringMixed(t *testing.T) {
	data := [][]string{
		{"Name", "Value"},
		{"Item1", "100"},
		{"Item2", "50"},
		{"Item3", "abc"}, // Non-numeric value
	}

	
	result, err := transform.Filter(data, "Value", transform.OpGreater, "60")
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	// Only numeric comparison should work, string values should be excluded
	if len(result) != 2 { // Header + Item1 only
		t.Errorf("Expected 2 rows, got %d", len(result))
	}
}

func TestFilterNoMatches(t *testing.T) {
	data := [][]string{
		{"Name", "Age"},
		{"Alice", "30"},
		{"Bob", "25"},
	}

	// Changed from FilterAdvanced to Filter
	result, err := transform.Filter(data, "Age", transform.OpEqual, "100")
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	// Should return only header row
	if len(result) != 1 {
		t.Errorf("Expected 1 row (header only), got %d", len(result))
	}
}