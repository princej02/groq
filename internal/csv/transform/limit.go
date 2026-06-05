package transform

func Limit(rows [][]string, n int) [][]string {
	if n <= 0 || len(rows) == 0 {
		return [][]string{}
	}

	if n >= len(rows) {
		// Return a copy to avoid modifying original
		result := make([][]string, len(rows))
		copy(result, rows)
		return result
	}

	result := make([][]string, n)
	copy(result, rows[:n])
	return result
}
