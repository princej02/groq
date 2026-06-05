package transform

import (
	"fmt"
	"strconv"
	"strings"
)

type Operator string

const (
	OpEqual       Operator = "=="
	OpNotEqual    Operator = "!="
	OpContains    Operator = "contains"
	OpNotContains Operator = "notcontains"
	OpGreater     Operator = ">"
	OpLess        Operator = "<"
	OpGreaterEq   Operator = ">="
	OpLessEq      Operator = "<="
)

func Filter(data [][]string, column string, op Operator, value string) ([][]string, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("empty data")
	}

	// Find column index
	header := data[0]
	colIndex := -1
	for i, col := range header {
		if strings.EqualFold(col, column) {
			colIndex = i
			break
		}
	}

	if colIndex == -1 {
		return nil, fmt.Errorf("column '%s' not found", column) // Match test expectation
	}

	result := [][]string{header}

	for i := 1; i < len(data); i++ {
		row := data[i]
		if colIndex >= len(row) {
			continue
		}

		cellValue := row[colIndex]
		if evaluateCondition(cellValue, op, value) {
			result = append(result, row)
		}
	}

	return result, nil
}

func evaluateCondition(cellValue string, op Operator, targetValue string) bool {
	switch op {
	case OpEqual:
		return strings.EqualFold(cellValue, targetValue)
	case OpNotEqual:
		return !strings.EqualFold(cellValue, targetValue)
	case OpContains:
		return strings.Contains(strings.ToLower(cellValue), strings.ToLower(targetValue))
	case OpNotContains:
		return !strings.Contains(strings.ToLower(cellValue), strings.ToLower(targetValue))
	case OpGreater, OpLess, OpGreaterEq, OpLessEq:
		// Try numeric comparison
		cellNum, err1 := strconv.ParseFloat(cellValue, 64)
		valNum, err2 := strconv.ParseFloat(targetValue, 64)

		if err1 != nil || err2 != nil {
			return false // Skip non-numeric values for numeric comparisons
		}

		switch op {
		case OpGreater:
			return cellNum > valNum
		case OpLess:
			return cellNum < valNum
		case OpGreaterEq:
			return cellNum >= valNum
		case OpLessEq:
			return cellNum <= valNum
		}
	}
	return false
}
