package output

import (
	"fmt"
	"io"
	"os"
	"text/tabwriter"
)

type TableConfig struct {
	MinWidth int
	TabWidth int
	Padding int
	PadChar byte
	Flags uint
	HeaderSeperator bool
}

func DefaultConfig() TableConfig {
	return TableConfig{
		MinWidth: 0,
		TabWidth: 8,
		Padding: 2,
		PadChar: ' ',
		Flags: tabwriter.AlignRight | tabwriter.Debug,
		HeaderSeperator: true,
	}
}

// PrintTableWithHeader prints a table with a custom header
func PrintTable(records [][]string) error {
	return PrintTableWithConfig(records, DefaultConfig(), os.Stdout)
}

// PrintTableWithHeaderAndConfig prints a table with custom header and config
func PrintTableWithConfig(records [][]string, config TableConfig, writer io.Writer) error {
	if len(records) == 0 {
		return nil
	}
	
	w := tabwriter.NewWriter(writer, config.MinWidth, config.TabWidth, config.Padding, config.PadChar, config.Flags)

	maxCols := 0
	for _, row := range records {
		if len(row) > maxCols {
			maxCols = len(row)
		}
	}

	if len(records) > 0 {
		for i, col := range records[0] {
			fmt.Fprint(w, col)
			if i < maxCols-1 {
				fmt.Fprint(w, "\t")
			}
		}
		fmt.Fprintln(w)

		if config.HeaderSeperator && len(records) > 1 {
			for i := 0; i < maxCols; i++ {
				if i < len(records[0]) {
					fmt.Fprint(w, "------")
				} else {
					fmt.Fprint(w, "------")
				}
				if i < maxCols-1 {
					fmt.Fprint(w, "\t")
				}
			}
			fmt.Fprintln(w)
		}
	}

	for i := 1; i < len(records); i++ {
		row := records[i]
		for j := 0; j< maxCols; j++ {
			if j < len(row) {
				fmt.Fprint(w, row[j])
			} else {
				fmt.Fprint(w, "")
			}
			if j < maxCols-1 {
				fmt.Fprint(w, "\t")
			}
		}
		fmt.Fprintln(w)
	}

	return w.Flush()
}


// PrettyPrint prints a table with automatic column width calculation
func PrettyPrint(records [][]string) error {
	if len(records) == 0 {
		return nil
	}

	// Calculate max width for each column
	maxCols := 0
	for _, row := range records {
		if len(row) > maxCols {
			maxCols = len(row)
		}
	}

	colWidths := make([]int, maxCols)
	for _, row := range records {
		for i, col := range row {
			if len(col) > colWidths[i] {
				colWidths[i] = len(col)
			}
		}
	}

	// Create a tabwriter with calculated widths
	minWidth := 0
	for _, width := range colWidths {
		if width > minWidth {
			minWidth = width
		}
	}

	config := DefaultConfig()
	config.MinWidth = minWidth
	config.Flags = tabwriter.AlignRight

	return PrintTableWithConfig(records, config, os.Stdout)
}

// PrintCSVStyle prints records in CSV style (comma-separated)
func PrintCSVStyle(records [][]string) error {
	for i, row := range records {
		for j, col := range row {
			fmt.Print(col)
			if j < len(row)-1 {
				fmt.Print(",")
			}
		}
		fmt.Println()
		if i == 0 && len(records) > 1 {
			// Print separator line after header
			for j := range row {
				fmt.Print("--------")
				if j < len(row)-1 {
					fmt.Print(",")
				}
			}
			fmt.Println()
		}
	}
	return nil
}

// PrintMarkdownTable prints records as a Markdown table
func PrintMarkdownTable(records [][]string) error {
	if len(records) == 0 {
		return nil
	}

	// Find max columns
	maxCols := 0
	for _, row := range records {
		if len(row) > maxCols {
			maxCols = len(row)
		}
	}

	// Print header
	for i := 0; i < maxCols; i++ {
		if i < len(records[0]) {
			fmt.Print("| ", records[0][i], " ")
		} else {
			fmt.Print("|   ")
		}
	}
	fmt.Println("|")

	// Print separator
	for i := 0; i < maxCols; i++ {
		fmt.Print("|")
		if i < len(records[0]) {
			fmt.Print("--------")
		} else {
			fmt.Print("--------")
		}
	}
	fmt.Println("|")

	// Print data rows
	for i := 1; i < len(records); i++ {
		row := records[i]
		for j := 0; j < maxCols; j++ {
			if j < len(row) {
				fmt.Print("| ", row[j], " ")
			} else {
				fmt.Print("|   ")
			}
		}
		fmt.Println("|")
	}

	return nil
}