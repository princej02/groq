package transform

import (
	"fmt"
	"strings"
)

func Select(data [][]string, cols []string) ([][]string, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("empty data")
	}
	if len(cols) == 0 {
		return [][]string{}, nil
	}

	header := data[0]
	indexes := []int{}
	missingCols := []string{}

	for _, target := range cols {
		found := false
		for i, colName := range header {
			if strings.EqualFold(colName, target) {
				indexes = append(indexes, i)
				found = true
				break
			}
		}
		if !found {
			missingCols = append(missingCols, target)
		}
	}

	if len(missingCols) > 0 {
		return nil, fmt.Errorf("columns not found: %v", missingCols)
	}

	newData := [][]string{}
	for _, row := range data {
		newRow := []string{}
		for _, idx := range indexes {
			if idx < len(row) {
				newRow = append(newRow, row[idx])
			} else {
				newRow = append(newRow, "") // pad missing values
			}
		}
		newData = append(newData, newRow)
	}

	return newData, nil
}
